package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
)

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240")).
	Padding(0, 1) // give left/right breathing room

const (
	defaultColumnWidth = 18
	columnPaddingWidth = 4   // approximate padding/border between columns when rendered
	tableFrameWidth    = 4   // border (2) + horizontal padding (1 per side)
	maxCellLength      = 100 // maximum characters to display in a table cell
)

// truncateString truncates a string to the specified maximum length,
// adding an ellipsis (…) if truncation occurs.
func truncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 1 {
		return "…"
	}
	return s[:max-1] + "…"
}

func NewTable(headers []string, data []map[string]interface{}) table.Model {
	// We will handle column visibility in the UpdateTableData or similar wrapper,
	// but bubbles/table doesn't support horizontal scrolling natively well for columns.
	// We can simulate it by only passing a subset of columns.

	// For initial creation, we might pass all, but let's define a helper that takes offset.
	return createTable(headers, data, 0, 0)
}

func createTable(headers []string, data []map[string]interface{}, offset, tableWidth int) table.Model {
	visibleHeaders := sliceVisibleHeaders(headers, offset, tableWidth)

	columns := buildColumns(visibleHeaders, tableWidth)
	rows := buildRows(data, visibleHeaders)

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(20), // Initial height, will be resized
	)

	t.SetStyles(defaultTableStyles())

	return t
}

func UpdateTableData(t table.Model, headers []string, data []map[string]interface{}, offset, tableWidth int) table.Model {
	visibleHeaders := sliceVisibleHeaders(headers, offset, tableWidth)

	oldCols := len(t.Columns())
	newCols := len(visibleHeaders)

	columns := buildColumns(visibleHeaders, tableWidth)
	rows := buildRows(data, visibleHeaders)

	// Order matters to avoid bubbles/table rendering with mismatched row/column lengths.
	// Shrinking columns: shrink rows first, then columns.
	// Growing columns: grow columns first, then rows.
	if newCols <= oldCols {
		t.SetRows(rows)
		t.SetColumns(columns)
	} else {
		t.SetColumns(columns)
		t.SetRows(rows)
	}

	return t
}

func (m *Model) refreshTable() {
	visibleHeaders := m.visibleHeaders()
	tableWidth := m.effectiveTableWidth()
	maxOffset := m.maxColumnOffset(tableWidth)

	if m.ColumnOffset > maxOffset {
		m.ColumnOffset = maxOffset
	} else if m.ColumnOffset < 0 {
		m.ColumnOffset = 0
	}

	m.Table = UpdateTableData(m.Table, visibleHeaders, m.FilteredData, m.ColumnOffset, tableWidth)
}

func sliceVisibleHeaders(headers []string, offset, tableWidth int) []string {
	if len(headers) == 0 {
		return nil
	}

	if offset < 0 {
		offset = 0
	}
	if offset >= len(headers) {
		return []string{}
	}

	maxCols := columnsThatFit(len(headers)-offset, tableWidth)

	return headers[offset : offset+maxCols]
}

func buildColumns(headers []string, tableWidth int) []table.Column {
	columns := make([]table.Column, len(headers))
	widths := columnWidths(len(headers), tableWidth)
	for i, h := range headers {
		columns[i] = table.Column{Title: h, Width: widths[i]}
	}
	return columns
}

func columnWidths(count int, tableWidth int) []int {
	widths := make([]int, count)
	if count == 0 {
		return widths
	}

	if tableWidth <= 0 {
		for i := range widths {
			widths[i] = defaultColumnWidth
		}
		return widths
	}

	usable := tableWidth
	minWidth := defaultColumnWidth

	// Spread the available width across columns while keeping a minimum width.
	baseWidth := (usable - columnPaddingWidth*(count-1)) / count
	if baseWidth < minWidth {
		baseWidth = minWidth
	}

	extra := (usable - columnPaddingWidth*(count-1)) - baseWidth*count
	for i := range widths {
		widths[i] = baseWidth
		if extra > 0 {
			widths[i]++
			extra--
		}
	}

	return widths
}

func columnsThatFit(remainingCols, tableWidth int) int {
	if remainingCols <= 0 {
		return 0
	}

	if tableWidth <= 0 {
		return remainingCols
	}

	usableWidth := tableWidth
	minColWidth := defaultColumnWidth + columnPaddingWidth

	cols := usableWidth / minColWidth
	if cols < 1 {
		cols = 1
	}
	if cols > remainingCols {
		cols = remainingCols
	}

	return cols
}

func (m *Model) effectiveTableWidth() int {
	tableWidth := m.Table.Width()
	if tableWidth <= 0 {
		if m.Width > 0 {
			tableWidth = m.Width - tableFrameWidth
		} else {
			tableWidth = 120 // fallback to avoid zero-width renders
		}
	}
	if tableWidth < 20 {
		tableWidth = 20
	}
	return tableWidth
}

func (m *Model) maxColumnOffset(tableWidth int) int {
	headers := m.visibleHeaders()
	if len(headers) == 0 {
		return 0
	}
	visible := columnsThatFit(len(headers), tableWidth)
	maxOffset := len(headers) - visible
	if maxOffset < 0 {
		return 0
	}
	return maxOffset
}

func buildRows(data []map[string]interface{}, headers []string) []table.Row {
	rows := make([]table.Row, len(data))
	for i, row := range data {
		r := make(table.Row, len(headers))
		for j, h := range headers {
			val := row[h]
			if val == nil {
				r[j] = "null"
			} else {
				// Format and truncate to prevent performance issues with large values
				formatted := fmt.Sprintf("%v", val)
				r[j] = truncateString(formatted, maxCellLength)
			}
		}
		rows[i] = r
	}
	return rows
}

func (m *Model) visibleHeaders() []string {
	if len(m.Headers) == 0 {
		return nil
	}

	visible := make([]string, 0, len(m.Headers))
	for _, h := range m.Headers {
		if !m.HiddenCols[h] {
			visible = append(visible, h)
		}
	}

	return visible
}
