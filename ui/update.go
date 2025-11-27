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
					return m, m.loadFile(filename)
				}
			case "ctrl+c":
				return m, tea.Quit
			}
		case ViewDetail:
			switch msg.String() {
			case "esc", "q":
				m.State = ViewTable
			case "up", "k":
				m.DetailViewport.LineUp(1)
			case "down", "j":
				m.DetailViewport.LineDown(1)
			case "pgup", "b":
				m.DetailViewport.HalfViewUp()
			case "pgdown", "f":
				m.DetailViewport.HalfViewDown()
			case "g":
				m.DetailViewport.GotoTop()
			case "G":
				m.DetailViewport.GotoBottom()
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

		// Adjust detail viewport size
		vpWidth := msg.Width - 6   // Leave some margin
		vpHeight := msg.Height - 8 // Leave space for header, footer, help
		if vpWidth < 40 {
			vpWidth = 40
		}
		if vpHeight < 10 {
			vpHeight = 10
		}
		m.DetailViewport.Width = vpWidth
		m.DetailViewport.Height = vpHeight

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
		return m, nil

	case errMsg:
		m.Err = msg.err
		// Maybe show error state or just print it?
		// For now, View handles m.Err check
		return m, nil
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
