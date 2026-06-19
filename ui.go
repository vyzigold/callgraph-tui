package main

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	callerBorderColor   = lipgloss.Color("63")
	selectedBorderColor = lipgloss.Color("205")
	calleeBorderColor   = lipgloss.Color("35")
	arrowColor          = lipgloss.Color("240")
	statusBg            = lipgloss.Color("235")
	statusFg            = lipgloss.Color("252")
	helpFg              = lipgloss.Color("242")
	dimFg               = lipgloss.Color("240")
	accentFg            = lipgloss.Color("205")
)

type Model struct {
	graph    *Graph
	layout   *Layout
	selected string
	width    int
	height   int

	searching     bool
	searchQuery   string
	searchResults []string
	searchIdx     int

	picking  bool // destination-picking mode
	pickSide int  // 0 = callers, 1 = callees
	pickIdx  int
}

func NewModel(g *Graph, l *Layout, selected string) Model {
	return Model{
		graph:    g,
		layout:   l,
		selected: selected,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		if m.searching {
			return m.updateSearch(msg)
		}
		if m.picking {
			return m.updatePicking(msg)
		}
		return m.updateNormal(msg)
	}
	return m, nil
}

func (m Model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "h":
		callers := m.graph.Reverse[m.selected]
		if len(callers) == 1 {
			m.selected = callers[0]
		} else if len(callers) > 1 {
			m.picking = true
			m.pickSide = 0
			m.pickIdx = 0
		}
	case "l":
		callees := m.graph.Forward[m.selected]
		if len(callees) == 1 {
			m.selected = callees[0]
		} else if len(callees) > 1 {
			m.picking = true
			m.pickSide = 1
			m.pickIdx = 0
		}
	case "j":
		m.moveDown()
	case "k":
		m.moveUp()
	case "/":
		m.searching = true
		m.searchQuery = ""
		m.searchResults = nil
		m.searchIdx = 0
	}
	return m, nil
}

func (m Model) updatePicking(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	list := m.pickList()
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.picking = false
	case "j", "down":
		if m.pickIdx < len(list)-1 {
			m.pickIdx++
		}
	case "k", "up":
		if m.pickIdx > 0 {
			m.pickIdx--
		}
	case "enter", "o":
		if m.pickIdx < len(list) {
			m.selected = list[m.pickIdx]
		}
		m.picking = false
	case "h":
		if m.pickSide == 0 {
			// picking callers, h goes deeper into callers — confirm
			if m.pickIdx < len(list) {
				m.selected = list[m.pickIdx]
			}
			m.picking = false
		} else {
			// picking callees, h goes back — cancel
			m.picking = false
		}
	case "l":
		if m.pickSide == 1 {
			// picking callees, l goes deeper into callees — confirm
			if m.pickIdx < len(list) {
				m.selected = list[m.pickIdx]
			}
			m.picking = false
		} else {
			// picking callers, l goes back — cancel
			m.picking = false
		}
	}
	return m, nil
}

func (m *Model) pickList() []string {
	if m.pickSide == 0 {
		return m.graph.Reverse[m.selected]
	}
	return m.graph.Forward[m.selected]
}

func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.searching = false
	case "enter":
		if len(m.searchResults) > 0 && m.searchIdx < len(m.searchResults) {
			m.selected = m.searchResults[m.searchIdx]
		}
		m.searching = false
	case "up":
		if m.searchIdx > 0 {
			m.searchIdx--
		}
	case "down":
		if m.searchIdx < len(m.searchResults)-1 {
			m.searchIdx++
		}
	case "backspace":
		if len(m.searchQuery) > 0 {
			m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
			m.doSearch()
		}
	default:
		key := msg.String()
		if len(key) == 1 && key[0] >= 32 && key[0] < 127 {
			m.searchQuery += key
			m.doSearch()
		}
	}
	return m, nil
}

func (m *Model) doSearch() {
	if m.searchQuery == "" {
		m.searchResults = nil
		m.searchIdx = 0
		return
	}
	q := strings.ToLower(m.searchQuery)
	var results []string
	for node := range m.graph.AllNodes {
		if strings.Contains(strings.ToLower(node), q) {
			results = append(results, node)
		}
	}
	sort.Strings(results)
	if len(results) > 50 {
		results = results[:50]
	}
	m.searchResults = results
	if m.searchIdx >= len(results) {
		m.searchIdx = 0
	}
}

func (m *Model) moveDown() {
	col := m.layout.NodeCol[m.selected]
	row := m.layout.NodeRow[m.selected]
	nodes := m.layout.Columns[col]
	if row+1 < len(nodes) {
		m.selected = nodes[row+1]
	}
}

func (m *Model) moveUp() {
	col := m.layout.NodeCol[m.selected]
	row := m.layout.NodeRow[m.selected]
	if row > 0 {
		nodes := m.layout.Columns[col]
		m.selected = nodes[row-1]
	}
}


func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	if m.searching {
		return m.searchView()
	}
	return m.graphView()
}

func (m Model) graphView() string {
	arrowW := 5
	panelW := (m.width - 2*arrowW) / 3
	if panelW < 20 {
		panelW = 20
	}
	panelContentW := panelW - 4
	panelH := m.height - 4
	if panelH < 5 {
		panelH = 5
	}
	nodeListH := panelH - 4

	callers := m.graph.Reverse[m.selected]
	callees := m.graph.Forward[m.selected]

	leftPickIdx := -1
	rightPickIdx := -1
	if m.picking && m.pickSide == 0 {
		leftPickIdx = m.pickIdx
	}
	if m.picking && m.pickSide == 1 {
		rightPickIdx = m.pickIdx
	}

	leftContent := m.renderNodeList(callers, panelContentW, nodeListH, leftPickIdx)
	rightContent := m.renderNodeList(callees, panelContentW, nodeListH, rightPickIdx)

	selShort := shortName(m.selected)
	if len(selShort) > panelContentW-2 {
		selShort = selShort[:panelContentW-3] + "…"
	}
	centerContent := lipgloss.NewStyle().
		Foreground(accentFg).
		Bold(true).
		Render("► " + selShort)

	leftHeader := lipgloss.NewStyle().Bold(true).Foreground(callerBorderColor).
		Render(fmt.Sprintf("Callers (%d)", len(callers)))
	centerHeader := lipgloss.NewStyle().Bold(true).Foreground(selectedBorderColor).
		Render("Selected")
	rightHeader := lipgloss.NewStyle().Bold(true).Foreground(calleeBorderColor).
		Render(fmt.Sprintf("Callees (%d)", len(callees)))

	makePanelStyle := func(borderColor lipgloss.Color, doubleBorder bool) lipgloss.Style {
		border := lipgloss.RoundedBorder()
		if doubleBorder {
			border = lipgloss.DoubleBorder()
		}
		return lipgloss.NewStyle().
			Width(panelContentW).
			Height(panelH - 2).
			Border(border).
			BorderForeground(borderColor).
			Padding(0, 1)
	}

	leftBorderColor := callerBorderColor
	rightBorderColor := calleeBorderColor
	if m.picking && m.pickSide == 0 {
		leftBorderColor = selectedBorderColor
	}
	if m.picking && m.pickSide == 1 {
		rightBorderColor = selectedBorderColor
	}

	leftPanel := makePanelStyle(leftBorderColor, m.picking && m.pickSide == 0).
		Render(leftHeader + "\n\n" + leftContent)
	centerPanel := makePanelStyle(selectedBorderColor, true).
		Render(centerHeader + "\n\n" + centerContent)
	rightPanel := makePanelStyle(rightBorderColor, m.picking && m.pickSide == 1).
		Render(rightHeader + "\n\n" + rightContent)

	arrowStr := lipgloss.NewStyle().Foreground(arrowColor).Render("─►")
	arrowCol := lipgloss.Place(arrowW, panelH, lipgloss.Center, lipgloss.Center, arrowStr)

	main := lipgloss.JoinHorizontal(lipgloss.Top,
		leftPanel, arrowCol, centerPanel, arrowCol, rightPanel)

	col := m.layout.NodeCol[m.selected]
	row := m.layout.NodeRow[m.selected]
	total := len(m.layout.Columns[col])
	statusText := fmt.Sprintf(" %s │ col %d │ %d/%d │ ←%d →%d",
		truncStr(m.selected, m.width-35), col, row+1, total, len(callers), len(callees))
	status := lipgloss.NewStyle().
		Width(m.width).
		Background(statusBg).
		Foreground(statusFg).
		Render(statusText)

	var helpText string
	if m.picking {
		helpText = " j↓ k↑ navigate │ Enter/o confirm │ Esc cancel"
	} else {
		helpText = " h← j↓ k↑ l→ navigate │ / search │ q quit"
	}
	help := lipgloss.NewStyle().
		Width(m.width).
		Foreground(helpFg).
		Render(helpText)

	return lipgloss.JoinVertical(lipgloss.Left, main, status, help)
}

func (m Model) renderNodeList(nodes []string, maxWidth, maxLines, pickIdx int) string {
	if len(nodes) == 0 {
		return lipgloss.NewStyle().Foreground(dimFg).Render("(none)")
	}

	// When picking, scroll the window to keep pickIdx visible
	start := 0
	visible := maxLines
	if visible < 1 {
		visible = 1
	}
	if len(nodes) > visible {
		if pickIdx >= 0 {
			if pickIdx >= visible {
				start = pickIdx - visible + 1
			}
		}
	}
	end := start + visible
	if end > len(nodes) {
		end = len(nodes)
	}

	var lines []string
	for i := start; i < end; i++ {
		node := nodes[i]
		name := shortName(node)
		if len(name) > maxWidth-4 {
			name = name[:maxWidth-5] + "…"
		}
		if i == pickIdx {
			line := lipgloss.NewStyle().
				Foreground(accentFg).Bold(true).
				Render("► " + name)
			lines = append(lines, line)
		} else {
			lines = append(lines, "  "+name)
		}
	}

	if len(nodes) > end {
		suffix := lipgloss.NewStyle().Foreground(dimFg).
			Render(fmt.Sprintf("  … +%d more", len(nodes)-end))
		lines = append(lines, suffix)
	}
	if start > 0 {
		prefix := lipgloss.NewStyle().Foreground(dimFg).
			Render(fmt.Sprintf("  … %d above", start))
		lines = append([]string{prefix}, lines...)
	}

	return strings.Join(lines, "\n")
}

func (m Model) searchView() string {
	boxW := m.width - 4
	if boxW < 40 {
		boxW = 40
	}
	innerW := boxW - 6

	header := lipgloss.NewStyle().Bold(true).Foreground(accentFg).Render("Search")

	input := lipgloss.NewStyle().Foreground(lipgloss.Color("252")).
		Render("/ " + m.searchQuery + "█")

	maxVisible := m.height - 12
	if maxVisible < 3 {
		maxVisible = 3
	}

	var resultLines []string
	if len(m.searchResults) > 0 {
		start := 0
		if m.searchIdx >= maxVisible {
			start = m.searchIdx - maxVisible + 1
		}
		end := start + maxVisible
		if end > len(m.searchResults) {
			end = len(m.searchResults)
		}

		for i := start; i < end; i++ {
			node := m.searchResults[i]
			display := node
			if len(display) > innerW-4 {
				display = display[:innerW-5] + "…"
			}
			if i == m.searchIdx {
				line := lipgloss.NewStyle().
					Foreground(accentFg).Bold(true).
					Render(fmt.Sprintf(" ► %s", display))
				resultLines = append(resultLines, line)
			} else {
				resultLines = append(resultLines, fmt.Sprintf("   %s", display))
			}
		}
	}

	var countInfo string
	if m.searchQuery == "" {
		countInfo = lipgloss.NewStyle().Foreground(dimFg).Render("Type to search…")
	} else if len(m.searchResults) == 0 {
		countInfo = lipgloss.NewStyle().Foreground(dimFg).Render("No results")
	} else {
		countInfo = lipgloss.NewStyle().Foreground(dimFg).
			Render(fmt.Sprintf("%d results", len(m.searchResults)))
	}

	body := header + "\n\n" + input + "\n\n" +
		strings.Join(resultLines, "\n") + "\n\n" + countInfo

	box := lipgloss.NewStyle().
		Width(innerW).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accentFg).
		Padding(1, 2).
		Render(body)

	centered := lipgloss.Place(m.width, m.height-1, lipgloss.Center, lipgloss.Center, box)

	help := lipgloss.NewStyle().
		Width(m.width).
		Foreground(helpFg).
		Render(" ↑/↓ navigate │ Enter select │ Esc cancel")

	return lipgloss.JoinVertical(lipgloss.Left, centered, help)
}

func truncStr(s string, max int) string {
	if max <= 3 {
		return "…"
	}
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
