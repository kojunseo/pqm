package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

func NewTable(headers []string, data []map[string]interface{}) table.Model {
	// We will handle column visibility in the UpdateTableData or similar wrapper,
	// but bubbles/table doesn't support horizontal scrolling natively well for columns.
	// We can simulate it by only passing a subset of columns.

	// For initial creation, we might pass all, but let's define a helper that takes offset.
	return createTable(headers, data, 0)
}

func createTable(headers []string, data []map[string]interface{}, offset int) table.Model {
	// Determine visible columns based on offset
	// We need to know the width available to know how many columns fit?
	// Or we just show from offset to end?
	// bubbles/table handles overflow by cutting off.
	// So if we just slice the headers from offset, it should work.

	visibleHeaders := headers
	if offset < len(headers) {
		visibleHeaders = headers[offset:]
	} else {
		visibleHeaders = []string{}
	}

	columns := make([]table.Column, len(visibleHeaders))
	for i, h := range visibleHeaders {
		columns[i] = table.Column{Title: h, Width: 15} // Default width
	}

	rows := make([]table.Row, len(data))
	for i, row := range data {
		r := make(table.Row, len(visibleHeaders))
		for j, h := range visibleHeaders {
			val := row[h]
			if val == nil {
				r[j] = "null"
			} else {
				r[j] = fmt.Sprintf("%v", val)
			}
		}
		rows[i] = r
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(20), // Initial height, will be resized
	)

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
	t.SetStyles(s)

	return t
}

func UpdateTableData(t table.Model, headers []string, data []map[string]interface{}, offset int) table.Model {
	// If we change columns, we might need to recreate the table or SetColumns.
	// bubbles/table allows SetColumns.

	visibleHeaders := headers
	if offset < len(headers) {
		visibleHeaders = headers[offset:]
	} else {
		visibleHeaders = []string{}
	}

	columns := make([]table.Column, len(visibleHeaders))
	for i, h := range visibleHeaders {
		columns[i] = table.Column{Title: h, Width: 15}
	}
	t.SetColumns(columns)

	rows := make([]table.Row, len(data))
	for i, row := range data {
		r := make(table.Row, len(visibleHeaders))
		for j, h := range visibleHeaders {
			val := row[h]
			if val == nil {
				r[j] = "null"
			} else {
				r[j] = fmt.Sprintf("%v", val)
			}
		}
		rows[i] = r
	}
	t.SetRows(rows)
	return t
}

func (m *Model) refreshTable() {
	maxOffset := len(m.Headers) - 1
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.ColumnOffset > maxOffset {
		m.ColumnOffset = maxOffset
	} else if m.ColumnOffset < 0 {
		m.ColumnOffset = 0
	}

	m.Table = UpdateTableData(m.Table, m.Headers, m.FilteredData, m.ColumnOffset)
}
