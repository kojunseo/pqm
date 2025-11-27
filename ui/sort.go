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

		// Handle nil values - sort them to the end
		if valI == nil && valJ == nil {
			return false
		}
		if valI == nil {
			return m.SortDesc
		}
		if valJ == nil {
			return !m.SortDesc
		}

		// Compare based on actual types
		result := compareValues(valI, valJ)
		if m.SortDesc {
			return result > 0
		}
		return result < 0
	})

	m.refreshTable()
}

// compareValues compares two values based on their actual types
// Returns: -1 if a < b, 0 if a == b, 1 if a > b
func compareValues(a, b interface{}) int {
	// Try to compare as numbers first
	numA, okA := toFloat64(a)
	numB, okB := toFloat64(b)

	if okA && okB {
		// Both are numbers, compare numerically
		if numA < numB {
			return -1
		} else if numA > numB {
			return 1
		}
		return 0
	}

	// Fall back to string comparison
	strA := fmt.Sprintf("%v", a)
	strB := fmt.Sprintf("%v", b)

	if strA < strB {
		return -1
	} else if strA > strB {
		return 1
	}
	return 0
}

// toFloat64 attempts to convert a value to float64
func toFloat64(val interface{}) (float64, bool) {
	switch v := val.(type) {
	case int:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint8:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	default:
		return 0, false
	}
}
