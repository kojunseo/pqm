package ui

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type State int

const (
	ViewTable State = iota
	ViewFilter
	ViewFilePrompt
	ViewDetail
	ViewColumns
)

type Model struct {
	Table        table.Model
	ColumnCursor int
	FilterInput  textinput.Model
	FileInput    textinput.Model
	State        State

	// Data
	RawData      []map[string]interface{}
	Headers      []string
	HiddenCols   map[string]bool
	FilteredData []map[string]interface{}

	// Meta
	Filename string
	Err      error

	// Sort
	SortCol  string
	SortDesc bool

	// Layout
	Width        int
	Height       int
	ColumnOffset int

	// Detail view
	DetailViewport viewport.Model
}

func NewModel(filename string, data []map[string]interface{}, headers []string) Model {
	t := NewTable(headers, data)

	ti := textinput.New()
	ti.Placeholder = "Filter..."
	ti.CharLimit = 156
	ti.Width = 20

	fi := textinput.New()
	fi.Placeholder = "Enter parquet filename..."
	fi.CharLimit = 156
	fi.Width = 40
	fi.Focus()

	state := ViewTable
	if filename == "" {
		state = ViewFilePrompt
	}

	// Initialize detail viewport
	vp := viewport.New(80, 20)
	vp.Style = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		PaddingLeft(2).
		PaddingRight(2)

	m := Model{
		Table:          t,
		FilterInput:    ti,
		FileInput:      fi,
		State:          state,
		RawData:        data,
		Headers:        headers,
		HiddenCols:     map[string]bool{},
		FilteredData:   data,
		Filename:       filename,
		DetailViewport: vp,
	}

	if len(headers) > 0 {
		// Ensure initial render doesn't try to show all columns at once.
		m.refreshTable()
	}

	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m *Model) adjustLayout() {
	if m.Width > 0 {
		inputWidth := m.effectiveTableWidth()
		if inputWidth < 10 {
			inputWidth = 10
		}
		m.FilterInput.Width = inputWidth
	}

	if m.Height == 0 {
		return
	}

	availableHeight := m.Height - m.reservedLines()
	if availableHeight < 3 {
		availableHeight = 3
	}

	m.Table.SetHeight(availableHeight)
}

func (m Model) reservedLines() int {
	switch m.State {
	case ViewFilter:
		// Filter view needs space for the input (2), a spacer, help (3), another spacer, and the table border (2).
		return 9
	default:
		return 6 // status + help rows in table view
	}
}
