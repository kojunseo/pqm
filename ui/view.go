package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.Err != nil {
		return fmt.Sprintf("Error: %v\nPress q to quit", m.Err)
	}

	switch m.State {
	case ViewTable:
		return baseStyle.Render(m.Table.View()) + "\n" + m.statusBar() + "\n" + m.helpView()
	case ViewFilter:
		filterInput := m.filterInputView()

		return strings.Join([]string{filterInput, m.filterHelpView(), baseStyle.Render(m.Table.View())}, "\n\n")
	case ViewFilePrompt:
		return fmt.Sprintf("\n  Please enter the parquet file path:\n\n  %s\n\n  (Press Esc to quit)", m.FileInput.View())
	case ViewDetail:
		return m.detailView()
	default:
		return "Unknown state"
	}
}

func (m Model) statusBar() string {
	var status []string

	// Rows
	status = append(status, fmt.Sprintf("Rows: %d/%d", len(m.FilteredData), len(m.RawData)))

	// Sort
	if m.SortCol != "" {
		order := "ASC"
		if m.SortDesc {
			order = "DESC"
		}
		status = append(status, fmt.Sprintf("Sort: %s (%s)", m.SortCol, order))
	}

	// Filter
	if m.FilterInput.Value() != "" {
		status = append(status, fmt.Sprintf("Filter: %s", m.FilterInput.Value()))
	}

	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Render(strings.Join(status, " • "))
}

func (m Model) helpView() string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("  ↑/↓: navigate • q: quit • /: filter • esc: reset filter • d: row detail • g: top • f: page down • b: page up")
}

func (m Model) filterHelpView() string {
	help := []string{
		"Plain text searches all columns.",
		"Operators: =, !=, >, <, >=, <=, contains, like (%/_ wildcards, case-insensitive).",
		"Logic: &: AND, |: OR. Example: name like A% & score>=80.",
	}

	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Render("  " + strings.Join(help, "\n  "))
}

func (m Model) filterInputView() string {
	// Keep input on its own lines without additional styling to avoid clipping the cursor.
	return strings.Join([]string{
		"Filter",
		m.FilterInput.View(),
	}, "\n")
}
