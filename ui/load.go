package ui

import (
	"pqm/parquet"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) loadFile(filename string) tea.Cmd {
	return func() tea.Msg {
		rows, headers, err := parquet.ReadParquetFile(filename)
		if err != nil {
			return errMsg{err}
		}
		return fileLoadedMsg{rows, headers, filename}
	}
}

type fileLoadedMsg struct {
	rows     []map[string]interface{}
	headers  []string
	filename string
}

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }
