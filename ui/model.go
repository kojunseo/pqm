package ui

import (
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type State int

const (
	ViewTable State = iota
	ViewFilter
	ViewFilePrompt
	ViewDetail
)

type Model struct {
	Table       table.Model
	FilterInput textinput.Model
	FileInput   textinput.Model
	State       State

	// Data
	RawData      []map[string]interface{}
	Headers      []string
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

	return Model{
		Table:        t,
		FilterInput:  ti,
		FileInput:    fi,
		State:        state,
		RawData:      data,
		Headers:      headers,
		FilteredData: data,
		Filename:     filename,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}
