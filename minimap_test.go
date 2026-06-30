package main

import (
	"fmt"
	"regexp"
	"testing"
)

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

func buildTestGraph() *Graph {
	g := &Graph{
		Forward:  make(map[string][]string),
		Reverse:  make(map[string][]string),
		AllNodes: make(map[string]struct{}),
	}
	addEdge := func(from, to string) {
		g.AllNodes[from] = struct{}{}
		g.AllNodes[to] = struct{}{}
		g.Forward[from] = append(g.Forward[from], to)
		g.Reverse[to] = append(g.Reverse[to], from)
	}
	addEdge("start", "b")
	addEdge("start", "c")
	addEdge("b", "d")
	addEdge("c", "e")
	addEdge("c", "f")
	addEdge("d", "g")
	addEdge("e", "selected")
	addEdge("f", "selected")
	addEdge("g", "stop")
	addEdge("selected", "j")
	addEdge("j", "stop")
	for k := range g.Forward {
		g.Forward[k] = sortUnique(g.Forward[k])
	}
	for k := range g.Reverse {
		g.Reverse[k] = sortUnique(g.Reverse[k])
	}
	return g
}

func TestMinimapSmallGraph(t *testing.T) {
	g := buildTestGraph()
	layout := g.ComputeLayout()

	t.Log("Layout:")
	for i, col := range layout.Columns {
		t.Logf("  col %d: %v", i, col)
	}

	m := NewModel(g, layout, "selected", "start", "stop")
	m.width = 60
	m.height = 20
	m.showMinimap = true
	m.minimapCol = layout.NodeCol["selected"]
	m.minimapRow = layout.NodeRow["selected"]

	output := m.View()
	plain := stripANSI(output)
	t.Log("Minimap output:\n" + plain)
}

func TestMinimapFilteredGraph(t *testing.T) {
	g, err := ParseGraph("cg.txt")
	if err != nil {
		t.Skip("cg.txt not available:", err)
	}

	startNode, _ := g.FindNode("NewConnectionWithOptions")
	stopNode, _ := g.FindNode("IsRevoked")
	if startNode == "" || stopNode == "" {
		t.Skip("Could not find start/stop nodes")
	}

	fg := g.Filter(startNode, stopNode)
	layout := fg.ComputeLayout()

	t.Logf("Filtered graph: %d nodes, %d columns", len(fg.AllNodes), len(layout.Columns))
	maxRows := 0
	for i, col := range layout.Columns {
		if len(col) > maxRows {
			maxRows = len(col)
		}
		t.Logf("  col %d: %v", i, col)
	}
	t.Logf("  max rows in any column: %d", maxRows)

	m := NewModel(fg, layout, stopNode, startNode, stopNode)
	m.width = 120
	m.height = 40
	m.showMinimap = true
	m.minimapCol = layout.NodeCol[stopNode]
	m.minimapRow = layout.NodeRow[stopNode]

	output := m.View()
	plain := stripANSI(output)
	fmt.Println(plain)
}
