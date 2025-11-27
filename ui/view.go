package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.Err != nil {
		return fmt.Sprintf("Error: %v\nPress ^c to quit", m.Err)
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
	case ViewColumns:
		return m.columnManagerView()
	default:
		return "Unknown state"
	}
}

func (m Model) statusBar() string {
	var status []string

	// Rows
	status = append(status, fmt.Sprintf("Rows: %d/%d", len(m.FilteredData), len(m.RawData)))

	// Columns
	status = append(status, fmt.Sprintf("Cols: %d/%d", len(m.visibleHeaders()), len(m.Headers)))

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
	return lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("  ↑/↓: navigate • ←/→: columns • c: column view • q: quit • /: filter • esc: reset filter • d: row detail • g: top • f: page down • b: page up")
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

func (m Model) columnManagerView() string {
	summary := fmt.Sprintf(
		"Visible %d/%d • Hidden %d",
		len(m.visibleHeaders()),
		len(m.Headers),
		len(m.Headers)-len(m.visibleHeaders()),
	)

	sortSummary := "Sort: none"
	if m.SortCol != "" {
		order := "asc"
		if m.SortDesc {
			order = "desc"
		}
		sortSummary = fmt.Sprintf("Sort: %s (%s)", m.SortCol, order)
	}

	return strings.Join([]string{
		"Columns",
		m.columnListView(),
		lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("  " + summary + " • " + sortSummary),
		m.columnHelpView(),
	}, "\n\n")
}

func (m Model) columnHelpView() string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("  ↑/↓/j/k: navigate • v: toggle column • a: toggle all • s: sort by column • esc/q: back")
}
