package main

import (
	"fmt"
	"os"

	"pqm/parquet"
	"pqm/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	var filename string
	var rows []map[string]interface{}
	var headers []string
	var err error

	if len(os.Args) >= 2 {
		filename = os.Args[1]
		rows, headers, err = parquet.ReadParquetFile(filename)
		if err != nil {
			fmt.Printf("Error reading file: %v\n", err)
			os.Exit(1)
		}
	}

	p := tea.NewProgram(ui.NewModel(filename, rows, headers), tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
