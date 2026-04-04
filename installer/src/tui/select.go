package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/paulohgodinho/skills/installer/src/skill"
	"github.com/rivo/uniseg"
	"github.com/sahilm/fuzzy"
)

// ── styles ────────────────────────────────────────────────────────────────────

var (
	styleTitle    = lipgloss.NewStyle().Bold(true)
	styleHint     = lipgloss.NewStyle().Faint(true)
	styleCategory = lipgloss.NewStyle().Faint(true)
	styleCursor   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	styleSelected = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF69B4"))
	styleMatch    = lipgloss.NewStyle().Bold(true).Underline(true)
	styleError    = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
)

const (
	allLabel   = "All"
	headerRows = 5 // title + hint + blank + input + blank
	footerRows = 1 // error hint line (always reserved, blank when not active)
)

// matchItem holds a fuzzy.Match result paired with the original skill index.
type matchItem struct {
	skillIdx       int
	matchedIndexes []int // visible character positions that matched
}

// selectModel is the bubbletea model for Step 1 (skill selection).
type selectModel struct {
	skills  []skill.Skill // all discovered skills
	matches []matchItem   // currently visible items after fuzzy filter
	names   []string      // pre-built name strings for fuzzy.Find

	selected map[int]bool // indices into skills that are selected
	allSel   bool         // whether All is selected

	input   textinput.Model
	cursor  int  // cursor position in the visible list (0 = All item)
	errHint bool // show "select at least one" hint

	termH int
	termW int
	vp    viewport.Model

	done    bool
	aborted bool
}

func newSelectModel(skills []skill.Skill) selectModel {
	ti := textinput.New()
	ti.Placeholder = "filter skills..."
	ti.Focus()
	ti.CharLimit = 64

	names := make([]string, len(skills))
	for i, s := range skills {
		names[i] = s.Name
	}

	// Start with a safe default terminal size; will be corrected by
	// tea.WindowSizeMsg before the first render in practice.
	const defaultH, defaultW = 24, 80
	vp := viewport.New(defaultW, defaultH-headerRows-footerRows)
	// Disable all default viewport key bindings — we drive scrolling
	// ourselves based on cursor position.
	vp.KeyMap = viewport.KeyMap{}
	vp.MouseWheelEnabled = false

	m := selectModel{
		skills:   skills,
		names:    names,
		selected: map[int]bool{},
		input:    ti,
		termH:    defaultH,
		termW:    defaultW,
		vp:       vp,
	}
	m.applyFilter()
	return m
}

// visibleCount returns the total number of rows in the list (All + filtered skills).
func (m selectModel) visibleCount() int {
	return 1 + len(m.matches)
}

// applyFilter recomputes m.matches based on the current input value using
// github.com/sahilm/fuzzy. When the query is empty all items are shown with
// no highlighted characters (same behaviour as gum's matchAll helper).
func (m *selectModel) applyFilter() {
	q := m.input.Value()
	m.matches = m.matches[:0]

	if q == "" {
		for i := range m.skills {
			m.matches = append(m.matches, matchItem{skillIdx: i})
		}
	} else {
		results := fuzzy.Find(q, m.names)
		for _, r := range results {
			visPositions := bytePosToVisCharPositions(m.names[r.Index], r.MatchedIndexes)
			m.matches = append(m.matches, matchItem{
				skillIdx:       r.Index,
				matchedIndexes: visPositions,
			})
		}
	}

	// Clamp cursor.
	if m.cursor >= m.visibleCount() {
		m.cursor = m.visibleCount() - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}

	m.setViewportContent()
	m.scrollToCursor()
}

// setViewportContent renders every visible list row into the viewport.
func (m *selectModel) setViewportContent() {
	var sb strings.Builder

	// All item.
	allBullet := "○"
	allStyle := lipgloss.NewStyle()
	if m.allSel {
		allBullet = "●"
		allStyle = styleSelected
	}
	prefix := "  "
	if m.cursor == 0 {
		prefix = styleCursor.Render("▶ ")
		allStyle = styleCursor
	}
	sb.WriteString(prefix + allStyle.Render(allBullet+" "+allLabel))

	// Skill items.
	for i, item := range m.matches {
		s := m.skills[item.skillIdx]
		row := i + 1
		bullet := "○"
		nameStyle := lipgloss.NewStyle()
		if m.selected[item.skillIdx] {
			bullet = "●"
			nameStyle = styleSelected
		}
		rowPrefix := "  "
		if m.cursor == row {
			rowPrefix = styleCursor.Render("▶ ")
			nameStyle = styleCursor
		}
		catPart := ""
		if s.Category != "" {
			catPart = styleCategory.Render(s.Category + " / ")
		}
		namePart := renderWithHighlights(s.Name, item.matchedIndexes, nameStyle)
		sb.WriteString("\n" + rowPrefix + nameStyle.Render(bullet) + " " + catPart + namePart)
	}

	m.vp.SetContent(sb.String())
}

// scrollToCursor ensures the cursor row is within the visible viewport window.
func (m *selectModel) scrollToCursor() {
	if m.cursor < m.vp.YOffset {
		m.vp.SetYOffset(m.cursor)
	} else if m.cursor >= m.vp.YOffset+m.vp.Height {
		m.vp.SetYOffset(m.cursor - m.vp.Height + 1)
	}
}

// toggleCursor toggles selection on the item at the current cursor position.
func (m *selectModel) toggleCursor() {
	if m.cursor == 0 {
		m.allSel = !m.allSel
		if m.allSel {
			for i := range m.skills {
				m.selected[i] = true
			}
		} else {
			m.selected = map[int]bool{}
		}
		return
	}
	idx := m.matches[m.cursor-1].skillIdx
	if m.selected[idx] {
		delete(m.selected, idx)
		m.allSel = false
	} else {
		m.selected[idx] = true
		if len(m.selected) == len(m.skills) {
			m.allSel = true
		}
	}
}

// selectedSkills returns the slice of skills that are selected.
func (m selectModel) selectedSkills() []skill.Skill {
	out := []skill.Skill{}
	for i, s := range m.skills {
		if m.selected[i] {
			out = append(out, s)
		}
	}
	return out
}

// bytePosToVisCharPositions converts a slice of byte offsets within s to the
// corresponding visible-character (grapheme-cluster) positions.
func bytePosToVisCharPositions(s string, bytePositions []int) []int {
	if len(bytePositions) == 0 {
		return nil
	}
	byteToVis := make(map[int]int, len(s))
	gr := uniseg.NewGraphemes(s)
	visIdx := 0
	byteIdx := 0
	for gr.Next() {
		runes := gr.Runes()
		for _, r := range runes {
			byteToVis[byteIdx] = visIdx
			byteIdx += len(string(r))
		}
		visIdx++
	}
	out := make([]int, 0, len(bytePositions))
	for _, bp := range bytePositions {
		if vp, ok := byteToVis[bp]; ok {
			out = append(out, vp)
		}
	}
	return out
}

// renderWithHighlights renders name applying highlight style at the given
// visible character positions and base style everywhere else.
func renderWithHighlights(name string, positions []int, base lipgloss.Style) string {
	if len(positions) == 0 {
		return base.Render(name)
	}
	posSet := make(map[int]bool, len(positions))
	for _, p := range positions {
		posSet[p] = true
	}
	var sb strings.Builder
	gr := uniseg.NewGraphemes(name)
	visIdx := 0
	for gr.Next() {
		cluster := gr.Str()
		if posSet[visIdx] {
			sb.WriteString(styleMatch.Render(cluster))
		} else {
			sb.WriteString(base.Render(cluster))
		}
		visIdx++
	}
	return sb.String()
}

// ── tea.Model ─────────────────────────────────────────────────────────────────

func (m selectModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m selectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termH = msg.Height
		m.termW = msg.Width
		m.vp.Width = msg.Width
		m.vp.Height = msg.Height - headerRows - footerRows
		if m.vp.Height < 1 {
			m.vp.Height = 1
		}
		// Keep the text input width in sync so it clips correctly on narrow
		// terminals. Subtract 2 for the "> " prefix rendered in View().
		inputW := msg.Width - 2
		if inputW < 10 {
			inputW = 10
		}
		m.input.Width = inputW
		m.setViewportContent()
		m.scrollToCursor()
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			m.aborted = true
			return m, tea.Quit

		case tea.KeyEnter:
			if len(m.selected) == 0 {
				m.errHint = true
				return m, nil
			}
			m.errHint = false
			m.done = true
			return m, tea.Quit

		case tea.KeyUp:
			if m.cursor > 0 {
				m.cursor--
				m.setViewportContent()
				m.scrollToCursor()
			}
			return m, nil

		case tea.KeyDown:
			if m.cursor < m.visibleCount()-1 {
				m.cursor++
				m.setViewportContent()
				m.scrollToCursor()
			}
			return m, nil

		case tea.KeySpace:
			m.toggleCursor()
			m.errHint = false
			m.setViewportContent()
			return m, nil

		default:
			if msg.Type == tea.KeyRunes && msg.String() == "q" && m.input.Value() == "" {
				m.aborted = true
				return m, tea.Quit
			}
		}
	}

	// Delegate everything else to the text input.
	var cmd tea.Cmd
	prevVal := m.input.Value()
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != prevVal {
		m.cursor = 0
		m.applyFilter()
	}
	return m, cmd
}

func (m selectModel) View() string {
	var sb strings.Builder

	// Fixed header — always visible above the viewport.
	sb.WriteString(styleTitle.Render("Select skills to install"))
	sb.WriteString("\n")
	sb.WriteString(styleHint.Render("Type to filter · Space to select · Enter to confirm"))
	sb.WriteString("\n\n")
	sb.WriteString("> " + m.input.View())
	sb.WriteString("\n\n")

	// Scrollable list.
	sb.WriteString(m.vp.View())

	// Fixed footer — scroll indicator and/or error hint, always 1 line.
	scrollable := !m.vp.AtBottom()
	switch {
	case scrollable && m.errHint:
		sb.WriteString("\n" + styleHint.Render(fmt.Sprintf("↓ %d of %d", m.vp.YOffset+m.vp.Height, m.vp.TotalLineCount())) +
			"  " + styleError.Render("select at least one skill with Space"))
	case scrollable:
		sb.WriteString("\n" + styleHint.Render(fmt.Sprintf("↓ %d of %d skills visible", m.vp.YOffset+m.vp.Height, m.vp.TotalLineCount())))
	case m.errHint:
		sb.WriteString("\n" + styleError.Render("  select at least one skill with Space"))
	default:
		sb.WriteString("\n")
	}

	return sb.String()
}
