package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) detailView() string {
	if len(m.FilteredData) == 0 {
		return "No data to show details for."
	}

	// Get selected row
	// bubbles/table keeps track of selected index
	idx := m.Table.Cursor()
	if idx < 0 || idx >= len(m.FilteredData) {
		return "No row selected."
	}

	row := m.FilteredData[idx]

	// Render key-value pairs
	// Sort keys for consistent view? Or use Headers order?
	// Using Headers order is better.

	var content string
	style := lipgloss.NewStyle().PaddingLeft(2)
	keyStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))

	for _, h := range m.Headers {
		val := row[h]
		valStr := "null"
		if val != nil {
			valStr = fmt.Sprintf("%v", val)
		}
		content += fmt.Sprintf("%s: %s\n", keyStyle.Render(h), valStr)
	}

	return style.Render(fmt.Sprintf("\nRow Details (%d):\n\n%s\n(Press Esc to return)", idx, content))
}
