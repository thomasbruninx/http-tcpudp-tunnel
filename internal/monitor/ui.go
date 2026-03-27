package monitor

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	chserver "github.com/thomasbruninx/chisel-uds/server"
)

const maxLogLines = 2000

type ServerInfo struct {
	ConfigPath string
	ListenHost string
	ListenPort string
	Auth       string
	Reverse    bool
}

type serverStoppedMsg struct {
	err error
}

type logLineMsg string
type snapshotMsg chserver.MonitorSnapshot

type paneFocus int

const (
	focusTop paneFocus = iota
	focusBottom
)

type model struct {
	serverInfo ServerInfo
	state      *State
	tabs       []string
	activeTab  int
	tabOffsets []int
	focus      paneFocus

	logs      []string
	logOffset int

	width        int
	height       int
	topHeight    int
	bottomHeight int

	lines      <-chan string
	serverDone <-chan error
	onQuit     func()
	snapshotFn func() chserver.MonitorSnapshot

	status string
}

func NewModel(info ServerInfo, lines <-chan string, serverDone <-chan error, onQuit func(), snapshotFn func() chserver.MonitorSnapshot) tea.Model {
	return &model{
		serverInfo: info,
		state:      NewState(),
		tabs:       []string{"Server", "Clients", "Endpoints"},
		tabOffsets: make([]int, 3),
		focus:      focusBottom,
		lines:      lines,
		serverDone: serverDone,
		onQuit:     onQuit,
		snapshotFn: snapshotFn,
		status:     "running",
	}
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(waitForLogLine(m.lines), waitForServerDone(m.serverDone), waitForSnapshot(m.snapshotFn))
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.computeLayout()
		m.clampLogOffset()
		m.clampActiveTopOffset()
		return m, nil
	case logLineMsg:
		line := string(msg)
		m.logs = append(m.logs, line)
		if len(m.logs) > maxLogLines {
			extra := len(m.logs) - maxLogLines
			m.logs = m.logs[extra:]
			if m.logOffset > 0 {
				m.logOffset -= extra
				if m.logOffset < 0 {
					m.logOffset = 0
				}
			}
		}
		m.clampLogOffset()
		m.clampActiveTopOffset()
		return m, waitForLogLine(m.lines)
	case snapshotMsg:
		m.state.SetSnapshot(chserver.MonitorSnapshot(msg))
		m.clampActiveTopOffset()
		return m, waitForSnapshot(m.snapshotFn)
	case serverStoppedMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("stopped: %v", msg.err)
		} else {
			m.status = "stopped"
		}
		return m, tea.Quit
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.onQuit != nil {
				m.onQuit()
			}
			m.status = "stopping"
			return m, tea.Quit
		case "tab", "l", "right":
			m.activeTab = (m.activeTab + 1) % len(m.tabs)
			m.clampActiveTopOffset()
			return m, nil
		case "shift+tab", "h", "left":
			m.activeTab = (m.activeTab - 1 + len(m.tabs)) % len(m.tabs)
			m.clampActiveTopOffset()
			return m, nil
		case "ctrl+w", "f":
			if m.focus == focusTop {
				m.focus = focusBottom
			} else {
				m.focus = focusTop
			}
			return m, nil
		case "up", "k":
			m.scrollFocused(1)
			return m, nil
		case "down", "j":
			m.scrollFocused(-1)
			return m, nil
		case "pgup":
			m.scrollFocused(m.focusedViewportLines())
			return m, nil
		case "pgdown":
			m.scrollFocused(-m.focusedViewportLines())
			return m, nil
		}
	}
	return m, nil
}

func (m *model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return "loading monitor..."
	}

	top := m.renderTopPane()
	bottom := m.renderBottomPane()
	footer := m.renderFooter()
	return lipgloss.JoinVertical(lipgloss.Left, top, bottom, footer)
}

func waitForLogLine(lines <-chan string) tea.Cmd {
	return func() tea.Msg {
		line, ok := <-lines
		if !ok {
			return nil
		}
		return logLineMsg(line)
	}
}

func waitForServerDone(done <-chan error) tea.Cmd {
	return func() tea.Msg {
		err, ok := <-done
		if !ok {
			return serverStoppedMsg{}
		}
		return serverStoppedMsg{err: err}
	}
}

func waitForSnapshot(snapshotFn func() chserver.MonitorSnapshot) tea.Cmd {
	return tea.Tick(350*time.Millisecond, func(time.Time) tea.Msg {
		if snapshotFn == nil {
			return snapshotMsg(chserver.MonitorSnapshot{})
		}
		return snapshotMsg(snapshotFn())
	})
}

func (m *model) computeLayout() {
	usableHeight := m.height - 3
	if usableHeight < 8 {
		usableHeight = m.height
	}

	top := int(float64(usableHeight) * 0.56)
	if top < 10 {
		top = 10
	}
	if top > usableHeight-8 {
		top = usableHeight - 8
	}
	if top < 3 {
		top = 3
	}
	bottom := usableHeight - top
	if bottom < 5 {
		bottom = 5
		top = usableHeight - bottom
		if top < 3 {
			top = 3
		}
	}
	m.topHeight = top
	m.bottomHeight = bottom
}

func (m *model) renderTopPane() string {
	outerW := m.paneWidth()
	innerW := max(1, outerW-2)
	innerH := max(1, m.topHeight-2)
	borderColor := lipgloss.Color("240")
	if m.focus == focusTop {
		borderColor = lipgloss.Color("39")
	}
	border := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(borderColor).
		Width(innerW).
		Height(innerH)

	inactive := lipgloss.NewStyle().Padding(0, 1).Foreground(lipgloss.Color("245"))
	active := lipgloss.NewStyle().Padding(0, 1).Foreground(lipgloss.Color("230")).Background(lipgloss.Color("33")).Bold(true)

	tabs := make([]string, 0, len(m.tabs))
	for i, t := range m.tabs {
		if i == m.activeTab {
			tabs = append(tabs, active.Render(t))
		} else {
			tabs = append(tabs, inactive.Render(t))
		}
	}
	tabsRow := lipgloss.JoinHorizontal(lipgloss.Left, tabs...)

	bodyHeight := innerH - 2
	if bodyHeight < 1 {
		bodyHeight = 1
	}
	lines := m.tabBodyLines(max(1, innerW-2))
	start, end := m.topSlice(lines, bodyHeight)
	visible := []string{}
	if len(lines) > 0 && end >= start {
		visible = lines[start:end]
	}
	body := strings.Join(renderScrollableLines(visible, len(lines), start, bodyHeight, innerW), "\n")

	content := lipgloss.JoinVertical(lipgloss.Left, tabsRow, body)
	return border.Render(content)
}

func (m *model) tabBodyLines(innerWidth int) []string {
	innerWidth = max(1, innerWidth)

	switch m.activeTab {
	case 0:
		c := m.state.Counters()
		lines := []string{
			fmt.Sprintf("Config file: %s", m.serverInfo.ConfigPath),
			fmt.Sprintf("Listen host: %s", m.serverInfo.ListenHost),
			fmt.Sprintf("Listen port: %s", m.serverInfo.ListenPort),
			fmt.Sprintf("Auth: %s", m.serverInfo.Auth),
			fmt.Sprintf("Reverse: %t", m.serverInfo.Reverse),
			fmt.Sprintf("Sessions: pending=%d connected=%d failed=%d disconnected=%d", c.PendingSessions, c.ConnectedSessions, c.FailedSessions, c.DisconnectedSessions),
			fmt.Sprintf("Endpoints: pending=%d active=%d failed=%d closed=%d", c.PendingEndpoints, c.ActiveEndpoints, c.FailedEndpoints, c.ClosedEndpoints),
			fmt.Sprintf("Status: %s", m.status),
		}
		return truncateLinesToWidth(lines, innerWidth)
	case 1:
		clients := m.state.Clients()
		if len(clients) == 0 {
			return []string{"No sessions"}
		}
		lines := []string{"Session   Status         Remote Address           Connected Since         Error"}
		for _, c := range clients {
			connectedAt := "-"
			if !c.ConnectedAt.IsZero() {
				connectedAt = c.ConnectedAt.Format(time.RFC3339)
			}
			lines = append(lines, fmt.Sprintf("%-8s  %-12s  %-22s  %-22s  %s", c.SessionID, c.Status, c.RemoteAddr, connectedAt, c.Error))
		}
		return truncateLinesToWidth(lines, innerWidth)
	default:
		endpoints := m.state.Endpoints()
		if len(endpoints) == 0 {
			return []string{"No endpoints"}
		}
		lines := []string{"Session   Status     Endpoint                               Last Error"}
		for _, e := range endpoints {
			lines = append(lines, fmt.Sprintf("%-8s  %-9s  %-36s  %s", e.SessionID, e.Status, e.Descriptor, e.LastError))
		}
		return truncateLinesToWidth(lines, innerWidth)
	}
}

func (m *model) renderBottomPane() string {
	outerW := m.paneWidth()
	innerWidth := max(1, outerW-2)
	innerHeight := max(1, m.bottomHeight-2)
	borderColor := lipgloss.Color("240")
	if m.focus == focusBottom {
		borderColor = lipgloss.Color("39")
	}
	border := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(borderColor).
		Width(innerWidth).
		Height(innerHeight)
	visibleLines := max(1, innerHeight)
	start, end := m.logSlice(visibleLines)

	logLines := m.logs
	total := len(logLines)
	if total == 0 {
		logLines = []string{"No logs yet"}
		total = 1
		start, end = 0, 1
	}
	visible := truncateLinesToWidth(logLines[start:end], max(1, innerWidth-2))
	body := renderScrollableLines(visible, total, start, visibleLines, innerWidth)
	content := strings.Join(body, "\n")
	return border.Render(content)
}

func (m *model) logViewportLines() int {
	lines := (m.bottomHeight - 2) - 1
	if lines < 1 {
		return 1
	}
	return lines
}

func (m *model) logSlice(visible int) (start, end int) {
	if len(m.logs) == 0 {
		return 0, 0
	}
	end = len(m.logs) - m.logOffset
	if end < 0 {
		end = 0
	}
	if end > len(m.logs) {
		end = len(m.logs)
	}
	start = end - visible
	if start < 0 {
		start = 0
	}
	return start, end
}

func (m *model) clampLogOffset() {
	maxOffset := len(m.logs) - 1
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.logOffset < 0 {
		m.logOffset = 0
	}
	if m.logOffset > maxOffset {
		m.logOffset = maxOffset
	}
}

func (m *model) topViewportLines() int {
	lines := (m.topHeight - 2) - 1
	if lines < 1 {
		return 1
	}
	return lines
}

func (m *model) topSlice(lines []string, visible int) (start, end int) {
	if len(lines) == 0 {
		return 0, 0
	}
	start = m.tabOffsets[m.activeTab]
	if start < 0 {
		start = 0
	}
	if start > len(lines)-1 {
		start = len(lines) - 1
	}
	end = start + visible
	if end > len(lines) {
		end = len(lines)
	}
	return start, end
}

func (m *model) clampActiveTopOffset() {
	lines := m.tabBodyLines(max(1, m.paneWidth()-4))
	visible := m.topViewportLines()
	maxOffset := len(lines) - visible
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.tabOffsets[m.activeTab] < 0 {
		m.tabOffsets[m.activeTab] = 0
	}
	if m.tabOffsets[m.activeTab] > maxOffset {
		m.tabOffsets[m.activeTab] = maxOffset
	}
}

func (m *model) scrollFocused(delta int) {
	if delta == 0 {
		return
	}
	if m.focus == focusBottom {
		m.logOffset += delta
		m.clampLogOffset()
		return
	}
	m.tabOffsets[m.activeTab] -= delta
	m.clampActiveTopOffset()
}

func (m *model) focusedViewportLines() int {
	if m.focus == focusBottom {
		return m.logViewportLines()
	}
	return m.topViewportLines()
}

func (m *model) renderFooter() string {
	footer := "ctrl+w/f switch focus | tab/shift+tab switch tabs | j/k or arrows scroll focused pane | q quit"
	footer = truncateLineToWidth(footer, m.paneWidth())
	return lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render(footer)
}

func truncateLinesToWidth(lines []string, width int) []string {
	if width < 1 {
		return lines
	}
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if lipgloss.Width(line) <= width {
			out = append(out, line)
			continue
		}
		out = append(out, lipgloss.NewStyle().MaxWidth(width).Render(line))
	}
	return out
}

func truncateLineToWidth(line string, width int) string {
	lines := truncateLinesToWidth([]string{line}, width)
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}

func renderScrollableLines(visible []string, total, start, rows, width int) []string {
	if rows < 1 {
		return nil
	}
	textWidth := width
	withBar := width >= 2
	if withBar {
		textWidth = max(1, width-2)
	}
	out := make([]string, 0, rows)
	scroll := scrollbarRows(total, len(visible), start, rows)
	for i := 0; i < rows; i++ {
		line := ""
		if i < len(visible) {
			line = truncateLineToWidth(visible[i], textWidth)
		}
		line = padRightToWidth(line, textWidth)
		if withBar {
			out = append(out, line+" "+string(scroll[i]))
		} else {
			out = append(out, line)
		}
	}
	return out
}

func scrollbarRows(total, visible, start, rows int) []rune {
	if rows < 1 {
		return nil
	}
	track := make([]rune, rows)
	for i := 0; i < rows; i++ {
		track[i] = '│'
	}
	if total <= rows || total <= visible || visible <= 0 {
		return track
	}

	thumb := int(math.Round(float64(rows) * float64(visible) / float64(total)))
	if thumb < 1 {
		thumb = 1
	}
	if thumb > rows {
		thumb = rows
	}
	maxThumbStart := rows - thumb
	maxStart := total - visible
	thumbStart := 0
	if maxThumbStart > 0 && maxStart > 0 {
		thumbStart = int(math.Round(float64(start) * float64(maxThumbStart) / float64(maxStart)))
	}
	for i := thumbStart; i < thumbStart+thumb && i < rows; i++ {
		track[i] = '█'
	}
	return track
}

func padRightToWidth(s string, width int) string {
	w := lipgloss.Width(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func (m *model) paneWidth() int {
	if m.width > 2 {
		return m.width - 2
	}
	return m.width
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
