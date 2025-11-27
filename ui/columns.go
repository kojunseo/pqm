package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

var (
	columnHiddenStyle   = lipgloss.NewStyle().Faint(true)
	columnSelectedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("229")).
				Background(lipgloss.Color("57")).
				Bold(false)
)

func (m *Model) enterColumnView() {
	m.State = ViewColumns
	m.refreshColumnTable()
	m.adjustLayout()
}

func (m *Model) refreshColumnTable() {
	if len(m.Headers) == 0 {
		m.ColumnCursor = 0
		return
	}

	if m.ColumnCursor < 0 {
		m.ColumnCursor = 0
	}

	if m.ColumnCursor >= len(m.Headers) {
		m.ColumnCursor = len(m.Headers) - 1
	}
}

func (m *Model) toggleColumnVisibility(column string) {
	if column == "" {
		return
	}
	if m.HiddenCols == nil {
		m.HiddenCols = map[string]bool{}
	}
	if m.HiddenCols[column] {
		delete(m.HiddenCols, column)
	} else {
		m.HiddenCols[column] = true
	}
	m.refreshTable()
	m.refreshColumnTable()
}

func (m *Model) toggleAllColumnsVisibility() {
	if len(m.HiddenCols) != len(m.Headers) {
		m.HiddenCols = map[string]bool{}
		for _, h := range m.Headers {
			m.HiddenCols[h] = true
		}
	} else {
		m.HiddenCols = map[string]bool{}
	}
	m.refreshTable()
	m.refreshColumnTable()
}

func (m *Model) selectedColumnName() string {
	if len(m.Headers) == 0 {
		return ""
	}
	if m.ColumnCursor < 0 || m.ColumnCursor >= len(m.Headers) {
		return ""
	}
	return m.Headers[m.ColumnCursor]
}

func (m *Model) moveColumnCursor(delta int) {
	if len(m.Headers) == 0 {
		m.ColumnCursor = 0
		return
	}

	m.ColumnCursor += delta
	if m.ColumnCursor < 0 {
		m.ColumnCursor = 0
	}
	if m.ColumnCursor >= len(m.Headers) {
		m.ColumnCursor = len(m.Headers) - 1
	}
}

func (m Model) columnListView() string {
	if len(m.Headers) == 0 {
		return baseStyle.Render("No columns loaded")
	}

	start, end := m.columnViewport()
	lines := make([]string, 0, end-start)

	for i := start; i < end; i++ {
		name := m.Headers[i]
		hidden := m.HiddenCols[name]

		visibility := "[x]"
		if hidden {
			visibility = "[ ]"
		}

		sortState := ""
		if m.SortCol == name {
			if m.SortDesc {
				sortState = "(desc)"
			} else {
				sortState = "(asc)"
			}
		}

		line := strings.TrimSpace(fmt.Sprintf("%s %s %s", visibility, name, sortState))
		cursor := "  "
		if i == m.ColumnCursor {
			cursor = "> "
		}

		row := cursor + line
		switch {
		case i == m.ColumnCursor && hidden:
			row = columnSelectedStyle.Faint(true).Render(row)
		case i == m.ColumnCursor:
			row = columnSelectedStyle.Render(row)
		case hidden:
			row = columnHiddenStyle.Render(row)
		}

		lines = append(lines, row)
	}

	return baseStyle.Render(strings.Join(lines, "\n"))
}

func (m Model) columnViewport() (int, int) {
	height := m.columnViewHeight()
	if height <= 0 || len(m.Headers) <= height {
		return 0, len(m.Headers)
	}

	start := m.ColumnCursor - height/2
	if start < 0 {
		start = 0
	}

	if start+height > len(m.Headers) {
		start = len(m.Headers) - height
	}

	return start, start + height
}

func (m Model) columnViewHeight() int {
	if m.Height == 0 {
		return len(m.Headers)
	}

	height := m.Height - m.reservedLines()
	if height < 3 {
		height = 3
	}

	return height
}

func defaultTableStyles() table.Styles {
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	return s
}
