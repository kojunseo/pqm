package ui

import (
	"fmt"
	"sort"
)

func (m *Model) sortData() {
	if m.SortCol == "" {
		return
	}

	sort.SliceStable(m.FilteredData, func(i, j int) bool {
		valI := m.FilteredData[i][m.SortCol]
		valJ := m.FilteredData[j][m.SortCol]

		// Simple string comparison for now
		// In a real app, we should type check
		var strI, strJ string
		if valI != nil {
			strI = fmt.Sprintf("%v", valI)
		}
		if valJ != nil {
			strJ = fmt.Sprintf("%v", valJ)
		}

		if m.SortDesc {
			return strI > strJ
		}
		return strI < strJ
	})

	m.refreshTable()
}
