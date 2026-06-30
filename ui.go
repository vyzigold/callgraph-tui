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
	graph     *Graph
	layout    *Layout
	selected  string
	startNode string
	stopNode  string
	width     int
	height    int

	searching     bool
	searchQuery   string
	searchResults []string
	searchIdx     int

	picking  bool // destination-picking mode
	pickSide int  // 0 = callers, 1 = callees
	pickIdx  int

	showMinimap bool
	minimapCol  int
	minimapRow  int

	history    []string
	historyIdx int

	bookmarks    [10]string
	bookmarkMode int // 0=inactive, 1=save, 2=goto
	bookmarkIdx  int
}

func NewModel(g *Graph, l *Layout, selected, startNode, stopNode string) Model {
	return Model{
		graph:      g,
		layout:     l,
		selected:   selected,
		startNode:  startNode,
		stopNode:   stopNode,
		history:    []string{selected},
		historyIdx: 0,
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
		if m.bookmarkMode != 0 {
			return m.updateBookmark(msg)
		}
		if m.searching {
			return m.updateSearch(msg)
		}
		if m.showMinimap {
			return m.updateMinimap(msg)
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
			m.navigateTo(callers[0])
		} else if len(callers) > 1 {
			m.picking = true
			m.pickSide = 0
			m.pickIdx = 0
		}
	case "l":
		callees := m.graph.Forward[m.selected]
		if len(callees) == 1 {
			m.navigateTo(callees[0])
		} else if len(callees) > 1 {
			m.picking = true
			m.pickSide = 1
			m.pickIdx = 0
		}
	case "p":
		if m.historyIdx > 0 {
			m.historyIdx--
			m.selected = m.history[m.historyIdx]
		}
	case "n":
		if m.historyIdx < len(m.history)-1 {
			m.historyIdx++
			m.selected = m.history[m.historyIdx]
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
	case "m":
		m.showMinimap = !m.showMinimap
		if m.showMinimap {
			m.minimapCol = m.layout.NodeCol[m.selected]
			m.minimapRow = m.layout.NodeRow[m.selected]
		}
	case "b":
		m.bookmarkMode = 1
		m.bookmarkIdx = 0
	case "g":
		m.bookmarkMode = 2
		m.bookmarkIdx = 0
	}
	return m, nil
}

func (m Model) updateMinimap(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	cols := m.layout.Columns
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "m", "esc":
		m.showMinimap = false
	case "h":
		if m.minimapCol > 0 {
			m.minimapCol--
			if m.minimapRow >= len(cols[m.minimapCol]) {
				m.minimapRow = len(cols[m.minimapCol]) - 1
			}
		}
	case "l":
		if m.minimapCol < len(cols)-1 {
			m.minimapCol++
			if m.minimapRow >= len(cols[m.minimapCol]) {
				m.minimapRow = len(cols[m.minimapCol]) - 1
			}
		}
	case "j":
		if m.minimapRow < len(cols[m.minimapCol])-1 {
			m.minimapRow++
		}
	case "k":
		if m.minimapRow > 0 {
			m.minimapRow--
		}
	case "o", "enter":
		m.navigateTo(cols[m.minimapCol][m.minimapRow])
		m.showMinimap = false
	}
	return m, nil
}

func (m Model) updateBookmark(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "esc":
		m.bookmarkMode = 0
	case "j", "down":
		if m.bookmarkIdx < 9 {
			m.bookmarkIdx++
		}
	case "k", "up":
		if m.bookmarkIdx > 0 {
			m.bookmarkIdx--
		}
	case "enter":
		if m.bookmarkMode == 1 {
			m.bookmarks[m.bookmarkIdx] = m.selected
		} else if m.bookmarks[m.bookmarkIdx] != "" {
			m.navigateTo(m.bookmarks[m.bookmarkIdx])
		}
		m.bookmarkMode = 0
	case "0", "1", "2", "3", "4", "5", "6", "7", "8", "9":
		idx := int(key[0] - '0')
		if m.bookmarkMode == 1 {
			m.bookmarks[idx] = m.selected
		} else if m.bookmarks[idx] != "" {
			m.navigateTo(m.bookmarks[idx])
		}
		m.bookmarkMode = 0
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
			m.navigateTo(list[m.pickIdx])
		}
		m.picking = false
	case "h":
		if m.pickSide == 0 {
			if m.pickIdx < len(list) {
				m.navigateTo(list[m.pickIdx])
			}
			m.picking = false
		} else {
			m.picking = false
		}
	case "l":
		if m.pickSide == 1 {
			if m.pickIdx < len(list) {
				m.navigateTo(list[m.pickIdx])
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
			m.navigateTo(m.searchResults[m.searchIdx])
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

func (m *Model) navigateTo(node string) {
	if node == m.selected {
		return
	}
	m.history = append(m.history[:m.historyIdx+1], node)
	m.historyIdx = len(m.history) - 1
	m.selected = node
}

func (m *Model) moveDown() {
	col := m.layout.NodeCol[m.selected]
	row := m.layout.NodeRow[m.selected]
	nodes := m.layout.Columns[col]
	if row+1 < len(nodes) {
		m.navigateTo(nodes[row+1])
	}
}

func (m *Model) moveUp() {
	col := m.layout.NodeCol[m.selected]
	row := m.layout.NodeRow[m.selected]
	if row > 0 {
		nodes := m.layout.Columns[col]
		m.navigateTo(nodes[row-1])
	}
}


func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	if m.bookmarkMode != 0 {
		return m.bookmarkView()
	}
	if m.searching {
		return m.searchView()
	}
	if m.showMinimap {
		return m.minimapView()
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
		helpText = " hjkl navigate │ p/n back/fwd │ b bookmark │ g goto │ / search │ m minimap │ q quit"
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

func (m Model) bookmarkView() string {
	boxW := m.width - 4
	if boxW < 40 {
		boxW = 40
	}
	innerW := boxW - 6

	var title string
	if m.bookmarkMode == 1 {
		title = "Save Bookmark"
	} else {
		title = "Go to Bookmark"
	}
	header := lipgloss.NewStyle().Bold(true).Foreground(accentFg).Render(title)

	var lines []string
	for i := 0; i < 10; i++ {
		label := "(empty)"
		if m.bookmarks[i] != "" {
			label = shortName(m.bookmarks[i])
			if len(label) > innerW-8 {
				label = label[:innerW-9] + "…"
			}
		}
		line := fmt.Sprintf(" %d  %s", i, label)
		if i == m.bookmarkIdx {
			line = lipgloss.NewStyle().Foreground(accentFg).Bold(true).
				Render(fmt.Sprintf(" ► %d  %s", i, label))
		} else if m.bookmarks[i] != "" {
			line = lipgloss.NewStyle().Foreground(statusFg).
				Render(line)
		} else {
			line = lipgloss.NewStyle().Foreground(dimFg).
				Render(line)
		}
		lines = append(lines, line)
	}

	body := header + "\n\n" + strings.Join(lines, "\n")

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
		Render(" 0-9 select slot │ j/k navigate │ Enter confirm │ Esc cancel")

	return lipgloss.JoinVertical(lipgloss.Left, centered, help)
}

func (m Model) minimapView() string {
	numCols := len(m.layout.Columns)
	if numCols == 0 {
		return "Empty graph"
	}

	maxRows := 0
	for _, col := range m.layout.Columns {
		if len(col) > maxRows {
			maxRows = len(col)
		}
	}

	viewW := m.width - 4
	viewH := m.height - 5
	if viewW < 10 {
		viewW = 10
	}
	if viewH < 3 {
		viewH = 3
	}

	// If the graph fits with Y-doubling, show individual nodes and edges.
	// Otherwise compress into a density map.
	gridH := maxRows*2 - 1
	if gridH <= viewH {
		return m.minimapDetail(numCols, maxRows, viewW, viewH)
	}
	return m.minimapDensity(numCols, maxRows, viewW, viewH)
}

func (m Model) minimapDetail(numCols, maxRows, viewW, viewH int) string {
	// Nodes at col*4, row*2. Three chars between columns for edge routing.
	gridW := (numCols-1)*4 + 1
	gridH := maxRows*2 - 1
	if gridW < 1 {
		gridW = 1
	}
	if gridH < 1 {
		gridH = 1
	}

	grid := make([][]rune, gridH)
	for i := range grid {
		row := make([]rune, gridW)
		for j := range row {
			row[j] = ' '
		}
		grid[i] = row
	}

	set := func(x, y int, ch rune) {
		if y >= 0 && y < gridH && x >= 0 && x < gridW && grid[y][x] == ' ' {
			grid[y][x] = ch
		}
	}

	nodeChar := func(node string) rune {
		if node == m.selected {
			return 'c'
		}
		if node == m.startNode || node == m.stopNode {
			return 's'
		}
		return 'o'
	}

	for col, nodes := range m.layout.Columns {
		gx := col * 4
		for _, node := range nodes {
			gy := m.layout.NodeRow[node] * 2
			if gy < gridH && gx < gridW {
				grid[gy][gx] = nodeChar(node)
			}
		}
	}

	for caller, callees := range m.graph.Forward {
		callerCol, ok1 := m.layout.NodeCol[caller]
		callerRow, ok2 := m.layout.NodeRow[caller]
		if !ok1 || !ok2 {
			continue
		}
		for _, callee := range callees {
			calleeCol, ok3 := m.layout.NodeCol[callee]
			calleeRow, ok4 := m.layout.NodeRow[callee]
			if !ok3 || !ok4 || calleeCol != callerCol+1 {
				continue
			}

			srcY := callerRow * 2
			dstY := calleeRow * 2
			dy := dstY - srcY

			for step := 1; step <= 3; step++ {
				x := callerCol*4 + step
				if dy == 0 {
					set(x, srcY, '─')
				} else {
					y := srcY + (step-1)*dy/2
					if dy > 0 {
						set(x, y, '╲')
					} else {
						set(x, y, '╱')
					}
				}
			}
		}
	}

	// Collect back-edges (calleeCol < callerCol), deduplicated by column pair.
	type colPair struct{ from, to int }
	var backs []colPair
	{
		backSet := make(map[colPair]bool)
		for caller, callees := range m.graph.Forward {
			callerCol := m.layout.NodeCol[caller]
			for _, callee := range callees {
				calleeCol := m.layout.NodeCol[callee]
				if calleeCol < callerCol {
					backSet[colPair{callerCol, calleeCol}] = true
				}
			}
		}
		for p := range backSet {
			backs = append(backs, p)
		}
	}

	if len(backs) > 0 {
		sort.Slice(backs, func(i, j int) bool {
			si := backs[i].from - backs[i].to
			sj := backs[j].from - backs[j].to
			if si != sj {
				return si < sj
			}
			return backs[i].from < backs[j].from
		})

		origH := gridH
		gridH = origH + 1 + len(backs)
		for i := origH; i < gridH; i++ {
			row := make([]rune, gridW)
			for j := range row {
				row[j] = ' '
			}
			grid = append(grid, row)
		}

		for i, be := range backs {
			y := origH + 1 + i
			leftX := be.to * 4
			rightX := be.from * 4

			grid[y][leftX] = '◄'
			for x := leftX + 1; x < rightX; x++ {
				grid[y][x] = '─'
			}
			grid[y][rightX] = '╯'

			for vy := 0; vy < y; vy++ {
				if grid[vy][rightX] == ' ' {
					grid[vy][rightX] = '│'
				}
			}
		}
	}

	// Draw cursor brackets around the hovered node.
	cx := m.minimapCol * 4
	cy := m.minimapRow * 2
	if cx-1 >= 0 && cy < gridH {
		grid[cy][cx-1] = '['
	}
	if cx+1 < gridW && cy < gridH {
		grid[cy][cx+1] = ']'
	}

	nodeStyle := lipgloss.NewStyle().Foreground(dimFg)
	currentStyle := lipgloss.NewStyle().Foreground(accentFg).Bold(true)
	startStopStyle := lipgloss.NewStyle().Foreground(calleeBorderColor).Bold(true)
	edgeStyle := lipgloss.NewStyle().Foreground(arrowColor)
	backEdgeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
	cursorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Bold(true)

	var lines []string
	for y := 0; y < gridH; y++ {
		var b strings.Builder
		for x := 0; x < gridW; x++ {
			ch := grid[y][x]
			switch ch {
			case 'c':
				b.WriteString(currentStyle.Render("c"))
			case 's':
				b.WriteString(startStopStyle.Render("s"))
			case 'o':
				b.WriteString(nodeStyle.Render("o"))
			case '─', '╲', '╱':
				b.WriteString(edgeStyle.Render(string(ch)))
			case '◄', '╯', '│':
				b.WriteString(backEdgeStyle.Render(string(ch)))
			case '[', ']':
				b.WriteString(cursorStyle.Render(string(ch)))
			default:
				b.WriteByte(' ')
			}
		}
		lines = append(lines, b.String())
	}

	return m.minimapFrame(strings.Join(lines, "\n"), numCols)
}

func (m Model) minimapDensity(numCols, maxRows, viewW, viewH int) string {
	rowsPerBin := (maxRows + viewH - 1) / viewH
	numBins := (maxRows + rowsPerBin - 1) / rowsPerBin

	type cell struct {
		count   int
		special byte // 'c', 's', or 0
	}
	grid := make([][]cell, numBins)
	for i := range grid {
		grid[i] = make([]cell, numCols)
	}

	for col, nodes := range m.layout.Columns {
		for _, node := range nodes {
			row := m.layout.NodeRow[node]
			bin := row / rowsPerBin
			if bin >= numBins {
				bin = numBins - 1
			}
			grid[bin][col].count++
			if node == m.selected {
				grid[bin][col].special = 'c'
			} else if (node == m.startNode || node == m.stopNode) && grid[bin][col].special != 'c' {
				grid[bin][col].special = 's'
			}
		}
	}

	maxCount := 0
	for y := 0; y < numBins; y++ {
		for x := 0; x < numCols; x++ {
			if grid[y][x].count > maxCount {
				maxCount = grid[y][x].count
			}
		}
	}

	densityChar := func(count, max int) string {
		if count == 0 {
			return " "
		}
		ratio := float64(count) / float64(max)
		switch {
		case ratio > 0.75:
			return "█"
		case ratio > 0.50:
			return "▓"
		case ratio > 0.25:
			return "▒"
		default:
			return "░"
		}
	}

	nodeStyle := lipgloss.NewStyle().Foreground(dimFg)
	currentStyle := lipgloss.NewStyle().Foreground(accentFg).Bold(true)
	startStopStyle := lipgloss.NewStyle().Foreground(calleeBorderColor).Bold(true)

	var lines []string
	for y := 0; y < numBins; y++ {
		var b strings.Builder
		for x := 0; x < numCols; x++ {
			if x > 0 {
				b.WriteByte(' ')
			}
			c := grid[y][x]
			switch c.special {
			case 'c':
				b.WriteString(currentStyle.Render("c"))
			case 's':
				b.WriteString(startStopStyle.Render("s"))
			default:
				b.WriteString(nodeStyle.Render(densityChar(c.count, maxCount)))
			}
		}
		lines = append(lines, b.String())
	}

	return m.minimapFrame(strings.Join(lines, "\n"), numCols)
}

func (m Model) minimapFrame(body string, numCols int) string {
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accentFg).
		Padding(0, 1).
		Render(body)

	oLegend := lipgloss.NewStyle().Foreground(dimFg).Render("o")
	cLegend := lipgloss.NewStyle().Foreground(accentFg).Bold(true).Render("c")
	sLegend := lipgloss.NewStyle().Foreground(calleeBorderColor).Bold(true).Render("s")
	cycleLegend := lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Render("◄──╯")
	legendText := lipgloss.NewStyle().Foreground(dimFg)
	legend := fmt.Sprintf(" %s%s  %s%s  %s%s  %s%s  %s",
		oLegend, legendText.Render("=node"),
		cLegend, legendText.Render("=current"),
		sLegend, legendText.Render("=start/stop"),
		cycleLegend, legendText.Render("=cycle"),
		legendText.Render(fmt.Sprintf("│  %d nodes  %d cols", len(m.graph.AllNodes), numCols)))

	hoveredName := ""
	if m.minimapCol < len(m.layout.Columns) && m.minimapRow < len(m.layout.Columns[m.minimapCol]) {
		hoveredName = m.layout.Columns[m.minimapCol][m.minimapRow]
	}
	hovered := lipgloss.NewStyle().Foreground(accentFg).
		Render(" ► " + truncStr(hoveredName, m.width-4))

	help := lipgloss.NewStyle().
		Width(m.width).
		Foreground(helpFg).
		Render(" hjkl navigate │ Enter/o select │ m/Esc close │ q quit")

	return lipgloss.JoinVertical(lipgloss.Left, box, hovered, legend, help)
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
