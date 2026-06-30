package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	start := flag.String("start", "", "start node for graph restriction (substring match)")
	stop := flag.String("stop", "", "stop node for graph restriction (substring match)")
	selected := flag.String("selected", "", "initially selected node (substring match)")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Usage: callgraph-tui [-start=NODE] [-stop=NODE] [-selected=NODE] <file>")
		os.Exit(1)
	}

	filename := flag.Arg(0)

	fmt.Fprintf(os.Stderr, "Loading %s…\n", filename)
	g, err := ParseGraph(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	edgeCount := 0
	for _, callees := range g.Forward {
		edgeCount += len(callees)
	}
	fmt.Fprintf(os.Stderr, "Loaded %d nodes, %d edges\n", len(g.AllNodes), edgeCount)

	if *start != "" {
		node, ok := g.FindNode(*start)
		if !ok {
			fmt.Fprintf(os.Stderr, "Start node %q not found (or ambiguous)\n", *start)
			os.Exit(1)
		}
		*start = node
	}
	if *stop != "" {
		node, ok := g.FindNode(*stop)
		if !ok {
			fmt.Fprintf(os.Stderr, "Stop node %q not found (or ambiguous)\n", *stop)
			os.Exit(1)
		}
		*stop = node
	}

	if *start != "" || *stop != "" {
		g = g.Filter(*start, *stop)
		fmt.Fprintf(os.Stderr, "After filtering: %d nodes\n", len(g.AllNodes))
	}

	if len(g.AllNodes) == 0 {
		fmt.Fprintln(os.Stderr, "No nodes in graph after filtering")
		os.Exit(1)
	}

	fmt.Fprintln(os.Stderr, "Computing layout…")
	layout := g.ComputeLayout()

	sel := ""
	if *selected != "" {
		node, ok := g.FindNode(*selected)
		if !ok {
			fmt.Fprintf(os.Stderr, "Selected node %q not found (or ambiguous)\n", *selected)
			os.Exit(1)
		}
		sel = node
	} else if *start != "" {
		sel = *start
	} else {
		sel = layout.Columns[0][0]
	}

	m := NewModel(g, layout, sel, *start, *stop)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
