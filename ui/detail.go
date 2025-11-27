package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	// Maximum characters to show for a value in detail view before truncation
	detailMaxChars = 1000
)

// detailView renders the detail view for the selected row with scrollable viewport
func (m Model) detailView() string {
	if len(m.FilteredData) == 0 {
		return "No data to show details for."
	}

	// Get selected row
	idx := m.Table.Cursor()
	if idx < 0 || idx >= len(m.FilteredData) {
		return "No row selected."
	}

	row := m.FilteredData[idx]

	// Build the detail content
	content := m.buildDetailContent(row)

	// If viewport is initialized, use it for scrolling
	if m.DetailViewport.Width > 0 {
		m.DetailViewport.SetContent(content)

		// Create header
		header := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			Render(fmt.Sprintf("Row Details (%d / %d)", idx+1, len(m.FilteredData)))

		// Create footer with navigation hints
		footer := lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Render("↑/↓: scroll • esc/q: back")

		// Scroll position indicator
		scrollInfo := ""
		if m.DetailViewport.TotalLineCount() > m.DetailViewport.Height {
			scrollPct := int(m.DetailViewport.ScrollPercent() * 100)
			scrollInfo = lipgloss.NewStyle().
				Foreground(lipgloss.Color("241")).
				Render(fmt.Sprintf(" • %d%%", scrollPct))
		}

		return fmt.Sprintf("\n%s\n\n%s\n\n%s%s",
			header,
			m.DetailViewport.View(),
			footer,
			scrollInfo)
	}

	// Fallback if viewport not initialized
	style := lipgloss.NewStyle().PaddingLeft(2)
	return style.Render(fmt.Sprintf("\nRow Details (%d):\n\n%s\n(Press Esc to return)", idx, content))
}

// buildDetailContent creates the formatted content for detail view
func (m Model) buildDetailContent(row map[string]interface{}) string {
	var builder strings.Builder
	keyStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	truncatedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Italic(true)

	for i, h := range m.Headers {
		val := row[h]
		valStr := "null"
		truncated := false

		if val != nil {
			fullStr := fmt.Sprintf("%v", val)
			if len(fullStr) > detailMaxChars {
				valStr = fullStr[:detailMaxChars]
				truncated = true
			} else {
				valStr = fullStr
			}
		}

		builder.WriteString(keyStyle.Render(h))
		builder.WriteString(": ")
		builder.WriteString(valStr)

		if truncated {
			builder.WriteString("\n")
			builder.WriteString(truncatedStyle.Render(fmt.Sprintf("  ... (truncated, %d total chars)", len(fmt.Sprintf("%v", val)))))
		}

		// Add spacing between fields (except last one)
		if i < len(m.Headers)-1 {
			builder.WriteString("\n\n")
		}
	}

	return builder.String()
}
