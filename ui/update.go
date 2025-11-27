package ui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.State {
		case ViewTable:
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "c":
				m.enterColumnView()
				return m, nil
			case "/":
				m.State = ViewFilter
				m.FilterInput.Focus()
				m.adjustLayout()
				return m, textinput.Blink
			case "right":
				if m.ColumnOffset < m.maxColumnOffset(m.effectiveTableWidth()) {
					m.ColumnOffset++
					m.refreshTable()
				}
			case "left":
				if m.ColumnOffset > 0 {
					m.ColumnOffset--
					m.refreshTable()
				}
			case "d":
				if len(m.FilteredData) > 0 {
					m.State = ViewDetail
				}
			case "esc":
				// Clear filter if active, else do nothing (or quit?)
				if m.FilterInput.Value() != "" {
					m.FilterInput.Reset()
					m.applyFilter()
				}
			}
		case ViewFilter:
			switch msg.String() {
			case "enter":
				m.applyFilter()
				m.State = ViewTable
				m.adjustLayout()
				m.FilterInput.Blur()
			case "esc":
				m.FilterInput.Reset()
				m.applyFilter()
				m.State = ViewTable
				m.adjustLayout()
				m.FilterInput.Blur()
			}
		case ViewFilePrompt:
			switch msg.String() {
			case "enter":
				filename := m.FileInput.Value()
				if filename != "" {
					// Load file
					// We need to call parquet.ReadParquetFile here.
					// But we can't import parquet in ui if ui is imported in main (circular dependency if we are not careful, but parquet is separate).
					// Yes, ui can import parquet.
					// Wait, ui imports parquet? No, currently ui doesn't import parquet.
					// We should probably return a command to load file?
					// Or just load it here synchronously (might freeze UI).
					// For now, synchronous is fine for local files.
					// But we need to import `pqm/parquet`.
					return m, m.loadFile(filename)
				}
			case "esc", "q", "ctrl+c":
				return m, tea.Quit
			}
		case ViewDetail:
			switch msg.String() {
			case "esc", "q":
				m.State = ViewTable
			}
		case ViewColumns:
			switch msg.String() {
			case "esc", "q":
				m.State = ViewTable
			case "up", "k":
				m.moveColumnCursor(-1)
			case "down", "j":
				m.moveColumnCursor(1)
			case "v":
				m.toggleColumnVisibility(m.selectedColumnName())
			case "a":
				m.toggleAllColumnsVisibility()
			case "s":
				col := m.selectedColumnName()
				if col != "" {
					if m.SortCol == col {
						m.SortDesc = !m.SortDesc
					} else {
						m.SortCol = col
						m.SortDesc = false
					}
					m.sortData()
				}
			}
		}
	case tea.MouseMsg:
		if msg.Action == tea.MouseActionRelease && msg.Button == tea.MouseButtonLeft {
			if m.State == ViewTable && msg.Y < 2 { // Assuming header is at top
				// Calculate which column was clicked
				x := 0
				for _, col := range m.Table.Columns() {
					if msg.X >= x && msg.X < x+col.Width {
						// Clicked this column
						if m.SortCol == col.Title {
							m.SortDesc = !m.SortDesc
						} else {
							m.SortCol = col.Title
							m.SortDesc = false
						}
						m.sortData()
						break
					}
					x += col.Width + 2 // +2 for padding/border? bubbles table adds spacing
					// Actually bubbles table default view might have different spacing.
					// We need to match the rendering.
					// Default styles have some padding.
				}
			}
		}
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		tableWidth := msg.Width - tableFrameWidth
		m.Table.SetWidth(tableWidth)
		m.adjustLayout()
		m.refreshTable()

	// Handle custom messages
	case fileLoadedMsg:
		m.RawData = msg.rows
		m.Headers = msg.headers
		m.FilteredData = msg.rows
		m.Filename = msg.filename
		m.ColumnOffset = 0
		m.ColumnCursor = 0
		m.HiddenCols = map[string]bool{}
		m.SortCol = ""
		m.SortDesc = false
		m.Table = NewTable(m.Headers, m.RawData)
		m.Table.SetWidth(m.Width - tableFrameWidth)
		m.adjustLayout()
		m.refreshTable()
		m.refreshColumnTable()
		m.State = ViewTable

	case errMsg:
		m.Err = msg.err
		// Maybe show error state or just print it?
		// For now, View handles m.Err check
	}

	switch m.State {
	case ViewTable:
		m.Table, cmd = m.Table.Update(msg)
	case ViewFilter:
		m.FilterInput, cmd = m.FilterInput.Update(msg)
	case ViewFilePrompt:
		m.FileInput, cmd = m.FileInput.Update(msg)
	}

	return m, cmd
}
