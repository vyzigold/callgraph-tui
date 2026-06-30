package main

import (
	"bufio"
	"os"
	"sort"
	"strings"
)

type Graph struct {
	Forward  map[string][]string
	Reverse  map[string][]string
	AllNodes map[string]struct{}
}

type Layout struct {
	NodeCol map[string]int
	NodeRow map[string]int
	Columns [][]string
}

func ParseGraph(filename string) (*Graph, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	g := &Graph{
		Forward:  make(map[string][]string),
		Reverse:  make(map[string][]string),
		AllNodes: make(map[string]struct{}),
	}

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		caller := strings.TrimSpace(parts[0])
		callee := strings.TrimSpace(parts[2])
		if caller == "" || callee == "" {
			continue
		}

		g.AllNodes[caller] = struct{}{}
		g.AllNodes[callee] = struct{}{}
		g.Forward[caller] = append(g.Forward[caller], callee)
		g.Reverse[callee] = append(g.Reverse[callee], caller)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	for k := range g.Forward {
		g.Forward[k] = sortUnique(g.Forward[k])
	}
	for k := range g.Reverse {
		g.Reverse[k] = sortUnique(g.Reverse[k])
	}

	return g, nil
}

func sortUnique(s []string) []string {
	if len(s) <= 1 {
		return s
	}
	sort.Strings(s)
	j := 0
	for i := 1; i < len(s); i++ {
		if s[i] != s[j] {
			j++
			s[j] = s[i]
		}
	}
	return s[:j+1]
}

func (g *Graph) Filter(start, stop string) *Graph {
	// Forward BFS from start, but don't traverse past stop.
	var reachFromStart map[string]struct{}
	if start != "" {
		reachFromStart = g.bfsBounded(start, true, stop)
	}
	// Reverse BFS from stop, but don't traverse past start.
	var reachToStop map[string]struct{}
	if stop != "" {
		reachToStop = g.bfsBounded(stop, false, start)
	}

	ng := &Graph{
		Forward:  make(map[string][]string),
		Reverse:  make(map[string][]string),
		AllNodes: make(map[string]struct{}),
	}

	for node := range g.AllNodes {
		if reachFromStart != nil {
			if _, ok := reachFromStart[node]; !ok {
				continue
			}
		}
		if reachToStop != nil {
			if _, ok := reachToStop[node]; !ok {
				continue
			}
		}
		ng.AllNodes[node] = struct{}{}
	}

	for caller, callees := range g.Forward {
		if _, ok := ng.AllNodes[caller]; !ok {
			continue
		}
		// Don't keep outgoing edges from the stop node.
		if stop != "" && caller == stop {
			continue
		}
		for _, callee := range callees {
			if _, ok := ng.AllNodes[callee]; !ok {
				continue
			}
			ng.Forward[caller] = append(ng.Forward[caller], callee)
			ng.Reverse[callee] = append(ng.Reverse[callee], caller)
		}
	}

	// Don't keep incoming edges to the start node.
	if start != "" {
		delete(ng.Reverse, start)
		for caller := range ng.Forward {
			filtered := ng.Forward[caller][:0]
			for _, callee := range ng.Forward[caller] {
				if callee != start {
					filtered = append(filtered, callee)
				}
			}
			if len(filtered) == 0 {
				delete(ng.Forward, caller)
			} else {
				ng.Forward[caller] = filtered
			}
		}
	}

	return ng
}

func (g *Graph) bfs(start string, forward bool) map[string]struct{} {
	return g.bfsBounded(start, forward, "")
}

func (g *Graph) bfsBounded(start string, forward bool, boundary string) map[string]struct{} {
	visited := map[string]struct{}{start: {}}
	queue := []string{start}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		// Include the boundary node but don't traverse past it.
		if boundary != "" && node == boundary {
			continue
		}

		var neighbors []string
		if forward {
			neighbors = g.Forward[node]
		} else {
			neighbors = g.Reverse[node]
		}
		for _, n := range neighbors {
			if _, ok := visited[n]; !ok {
				visited[n] = struct{}{}
				queue = append(queue, n)
			}
		}
	}
	return visited
}

func (g *Graph) ComputeLayout() *Layout {
	l := &Layout{
		NodeCol: make(map[string]int, len(g.AllNodes)),
		NodeRow: make(map[string]int, len(g.AllNodes)),
	}

	roots := make([]string, 0)
	for node := range g.AllNodes {
		if len(g.Reverse[node]) == 0 {
			roots = append(roots, node)
		}
	}
	sort.Strings(roots)

	if len(roots) == 0 {
		for node := range g.AllNodes {
			roots = append(roots, node)
			break
		}
	}

	visited := make(map[string]bool, len(g.AllNodes))
	queue := make([]string, 0, len(g.AllNodes)/4)
	for _, r := range roots {
		l.NodeCol[r] = 0
		visited[r] = true
		queue = append(queue, r)
	}

	maxCol := 0
	bfsForward := func() {
		for len(queue) > 0 {
			node := queue[0]
			queue = queue[1:]
			col := l.NodeCol[node]
			if col > maxCol {
				maxCol = col
			}
			for _, next := range g.Forward[node] {
				if !visited[next] {
					visited[next] = true
					l.NodeCol[next] = col + 1
					queue = append(queue, next)
				}
			}
		}
	}
	bfsForward()

	// Handle nodes in cycles: pick unvisited nodes, place them based on
	// their already-visited callers, then BFS forward from them.
	for {
		bestNode := ""
		bestCol := 0
		for node := range g.AllNodes {
			if visited[node] {
				continue
			}
			if bestNode == "" {
				bestNode = node
			}
			for _, caller := range g.Reverse[node] {
				if visited[caller] {
					col := l.NodeCol[caller] + 1
					if col > bestCol {
						bestCol = col
						bestNode = node
					}
				}
			}
		}
		if bestNode == "" {
			break
		}
		l.NodeCol[bestNode] = bestCol
		visited[bestNode] = true
		queue = append(queue, bestNode)
		bfsForward()
	}

	colMap := make(map[int][]string)
	for node, col := range l.NodeCol {
		colMap[col] = append(colMap[col], node)
	}

	l.Columns = make([][]string, maxCol+1)
	for col := 0; col <= maxCol; col++ {
		nodes := colMap[col]
		sort.Strings(nodes)
		l.Columns[col] = nodes
		for row, node := range nodes {
			l.NodeRow[node] = row
		}
	}

	g.minimizeCrossings(l, maxCol)

	return l
}

func (g *Graph) minimizeCrossings(l *Layout, maxCol int) {
	for iter := 0; iter < 4; iter++ {
		for c := 1; c <= maxCol; c++ {
			reorderByBarycenter(l, c, g.Reverse)
		}
		for c := maxCol - 1; c >= 0; c-- {
			reorderByBarycenter(l, c, g.Forward)
		}
	}
}

func reorderByBarycenter(l *Layout, col int, adj map[string][]string) {
	nodes := l.Columns[col]
	if len(nodes) <= 1 {
		return
	}

	type nodeBC struct {
		name string
		bc   float64
		idx  int
	}

	entries := make([]nodeBC, len(nodes))
	for i, n := range nodes {
		neighbors := adj[n]
		sum := 0.0
		count := 0
		for _, nb := range neighbors {
			if l.NodeCol[nb] != col {
				sum += float64(l.NodeRow[nb])
				count++
			}
		}
		bc := float64(1e9)
		if count > 0 {
			bc = sum / float64(count)
		}
		entries[i] = nodeBC{n, bc, i}
	}

	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].bc < entries[j].bc
	})

	for row, e := range entries {
		l.Columns[col][row] = e.name
		l.NodeRow[e.name] = row
	}
}

func (g *Graph) FindNode(substr string) (string, bool) {
	if _, ok := g.AllNodes[substr]; ok {
		return substr, true
	}
	var matches []string
	for node := range g.AllNodes {
		if strings.Contains(node, substr) {
			matches = append(matches, node)
		}
	}
	if len(matches) == 1 {
		return matches[0], true
	}
	return "", false
}

func shortName(fullName string) string {
	name := fullName
	if strings.HasPrefix(name, "(*") || strings.HasPrefix(name, "(") {
		closeIdx := strings.Index(name, ")")
		if closeIdx != -1 {
			openIdx := strings.Index(name, "(")
			inner := name[openIdx+1 : closeIdx]
			rest := name[closeIdx:]
			prefix := "("
			if strings.HasPrefix(inner, "*") {
				prefix = "(*"
				inner = inner[1:]
			}
			if lastSlash := strings.LastIndex(inner, "/"); lastSlash != -1 {
				inner = inner[lastSlash+1:]
			}
			return prefix + inner + rest
		}
	}
	if lastSlash := strings.LastIndex(name, "/"); lastSlash != -1 {
		return name[lastSlash+1:]
	}
	return name
}
