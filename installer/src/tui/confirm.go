package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/paulohgodinho/skills/installer/src/skill"
)

// ErrAborted is returned when the user quits without confirming.
var ErrAborted = errors.New("aborted")

// destination represents one install target option.
type destination struct {
	label  string
	path   string
	global bool // true for user-wide ("All projects") destinations
}

// confirmModel is the bubbletea model for Step 2 (confirmation + destination).
type confirmModel struct {
	skills []skill.Skill
	dests  []destination
	cursor int // active radio index
	termW  int

	done    bool
	back    bool
	aborted bool
}

func newConfirmModel(skills []skill.Skill) (confirmModel, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return confirmModel{}, fmt.Errorf("getting working directory: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return confirmModel{}, fmt.Errorf("getting home directory: %w", err)
	}

	dests := []destination{
		{
			label: "[Claude]   This project",
			path:  filepath.Join(cwd, ".claude", "skills"),
		},
		{
			label: "[OpenCode] This project",
			path:  filepath.Join(cwd, ".opencode", "skills"),
		},
		{
			label:  "[Claude]   All projects",
			path:   filepath.Join(home, ".claude", "skills"),
			global: true,
		},
		{
			label:  "[OpenCode] All projects",
			path:   filepath.Join(home, ".opencode", "skills"),
			global: true,
		},
	}

	return confirmModel{
		skills: skills,
		dests:  dests,
		termW:  80,
	}, nil
}

// selectedDestination returns the resolved path for the active radio option.
func (m confirmModel) selectedDestination() string {
	return m.dests[m.cursor].path
}

// ── tea.Model ─────────────────────────────────────────────────────────────────

func (m confirmModel) Init() tea.Cmd {
	return nil
}

func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.termW = msg.Width
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			m.aborted = true
			return m, tea.Quit

		case tea.KeyUp:
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil

		case tea.KeyDown:
			if m.cursor < len(m.dests)-1 {
				m.cursor++
			}
			return m, nil

		case tea.KeyEnter:
			m.done = true
			return m, tea.Quit

		case tea.KeyBackspace:
			m.back = true
			return m, tea.Quit

		case tea.KeyRunes:
			switch msg.String() {
			case "q":
				m.aborted = true
				return m, tea.Quit
			case "b":
				m.back = true
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m confirmModel) View() string {
	var sb strings.Builder

	// Section A: selected skills in 3-column grid.
	cols := 3
	if m.termW < 60 {
		cols = 1
	} else if m.termW < 80 {
		cols = 2
	}
	colW := (m.termW - 4) / cols
	if colW < 20 {
		colW = 20
	}

	sb.WriteString(styleTitle.Render(fmt.Sprintf("Skills to install (%d):", len(m.skills))))
	sb.WriteString("\n\n")

	for i, s := range m.skills {
		cell := fmt.Sprintf("%-*s", colW, s.Name)
		sb.WriteString("  " + cell)
		if (i+1)%cols == 0 {
			sb.WriteString("\n")
		}
	}
	if len(m.skills)%cols != 0 {
		sb.WriteString("\n")
	}

	// Section B: destination radio.
	sb.WriteString("\n")
	sb.WriteString(styleTitle.Render("Install destination:"))
	sb.WriteString("\n\n")

	for i, d := range m.dests {
		indicator := "  "
		labelStyle := lipgloss.NewStyle()
		if d.global {
			labelStyle = styleHint
		}
		if i == m.cursor {
			indicator = styleCursor.Render("▶ ")
			labelStyle = styleCursor
		}
		notRecommended := ""
		if d.global {
			notRecommended = styleHint.Render(" (Not Recommended)")
		}
		dimPath := styleHint.Render("  " + d.path)
		sb.WriteString(indicator + labelStyle.Render(d.label) + notRecommended + dimPath)
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString(styleHint.Render("Note: global installation adds skills to every AI session regardless of"))
	sb.WriteString("\n")
	sb.WriteString(styleHint.Render("project. This causes context bloat and context rot. Only install the skills"))
	sb.WriteString("\n")
	sb.WriteString(styleHint.Render("you need for this project — prefer a local install."))
	sb.WriteString("\n\n")
	sb.WriteString(styleHint.Render("b: back · Enter: install · q/Ctrl+C: quit"))
	sb.WriteString("\n")

	return sb.String()
}

// ── RunSelect orchestrates Step 1 → Step 2 ───────────────────────────────────

// RunSelect runs the full two-step TUI. It returns the selected skills,
// the resolved destination path, and any error. ErrAborted is returned
// if the user presses Ctrl+C or q.
func RunSelect(skills []skill.Skill) ([]skill.Skill, string, error) {
	// prevSelected preserves skill selections when the user navigates back.
	prevSelected := map[int]bool{}

	for {
		// ── Step 1 ──────────────────────────────────────────────────────────
		sel := newSelectModel(skills)
		sel.selected = prevSelected
		if len(prevSelected) == len(skills) && len(skills) > 0 {
			sel.allSel = true
		}

		p1 := tea.NewProgram(sel, tea.WithAltScreen())
		m1, err := p1.Run()
		if err != nil {
			return nil, "", fmt.Errorf("running selection UI: %w", err)
		}
		finalSel, ok := m1.(selectModel)
		if !ok {
			return nil, "", fmt.Errorf("unexpected model type from selection UI")
		}
		if finalSel.aborted || !finalSel.done {
			return nil, "", ErrAborted
		}

		selected := finalSel.selectedSkills()

		// ── Step 2 ──────────────────────────────────────────────────────────
		conf, err := newConfirmModel(selected)
		if err != nil {
			return nil, "", err
		}
		p2 := tea.NewProgram(conf, tea.WithAltScreen())
		m2, err := p2.Run()
		if err != nil {
			return nil, "", fmt.Errorf("running confirmation UI: %w", err)
		}
		finalConf, ok := m2.(confirmModel)
		if !ok {
			return nil, "", fmt.Errorf("unexpected model type from confirmation UI")
		}
		if finalConf.aborted {
			return nil, "", ErrAborted
		}
		if finalConf.back {
			// Preserve current selections and loop back to Step 1.
			prevSelected = finalSel.selected
			continue
		}

		return selected, finalConf.selectedDestination(), nil
	}
}
