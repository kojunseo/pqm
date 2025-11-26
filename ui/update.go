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
			case "/":
				m.State = ViewFilter
				m.FilterInput.Focus()
				return m, textinput.Blink
			case "right":
				if m.ColumnOffset < len(m.Headers)-1 {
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
				m.FilterInput.Blur()
			case "esc":
				m.State = ViewTable
				m.FilterInput.Blur()
				m.FilterInput.Reset()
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
		m.Table.SetWidth(msg.Width - 4)
		m.Table.SetHeight(msg.Height - 5) // Reserve space for help/filter

	// Handle custom messages
	case fileLoadedMsg:
		m.RawData = msg.rows
		m.Headers = msg.headers
		m.FilteredData = msg.rows
		m.Filename = msg.filename
		m.ColumnOffset = 0
		m.Table = NewTable(m.Headers, m.RawData)
		m.Table.SetWidth(m.Width - 4)
		m.Table.SetHeight(m.Height - 5)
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
