package ui

import (
	"fmt"
	"strconv"
	"strings"
)

func (m *Model) applyFilter() {
	filter := m.FilterInput.Value()
	if filter == "" {
		m.FilteredData = m.RawData
		m.refreshTable()
		return
	}

	// Parse filter string
	// Support simple AND (&) and OR (|) logic.
	// Precedence: OR splits first, then AND.
	// e.g. "a>1 & b<2 | c=3" -> (a>1 & b<2) OR (c=3)

	orParts := strings.Split(filter, "|")

	m.FilteredData = nil
	for _, row := range m.RawData {
		matchOr := false
		for _, orPart := range orParts {
			andParts := strings.Split(orPart, "&")
			matchAnd := true
			for _, andPart := range andParts {
				cond := strings.TrimSpace(andPart)
				if cond == "" {
					continue
				}
				if !checkConditionString(row, cond) {
					matchAnd = false
					break
				}
			}
			if matchAnd {
				matchOr = true
				break
			}
		}

		if matchOr {
			m.FilteredData = append(m.FilteredData, row)
		}
	}

	m.refreshTable()
}

func checkConditionString(row map[string]interface{}, condition string) bool {
	var op string
	var col string
	var val string

	for _, o := range []string{">=", "<=", "!=", "=", ">", "<"} {
		if idx := strings.Index(condition, o); idx != -1 {
			op = o
			col = strings.TrimSpace(condition[:idx])
			val = strings.TrimSpace(condition[idx+len(o):])
			break
		}
	}

	if op == "" {
		lowerCond := strings.ToLower(condition)
		for _, o := range []string{"contains", "like"} {
			needle := " " + o + " "
			if idx := strings.Index(lowerCond, needle); idx != -1 {
				op = o
				col = strings.TrimSpace(condition[:idx])
				val = strings.TrimSpace(condition[idx+len(needle):])
				break
			}
		}
	}

	if op == "" {
		// Global search
		for _, v := range row {
			if strings.Contains(strings.ToLower(fmt.Sprintf("%v", v)), strings.ToLower(condition)) {
				return true
			}
		}
		return false
	}

	// Column filter
	rowVal, ok := row[col]
	if ok {
		return checkCondition(rowVal, op, val)
	}
	return false
}

func checkCondition(rowVal interface{}, op, filterVal string) bool {
	strVal := fmt.Sprintf("%v", rowVal)

	// Handle null
	if filterVal == "null" {
		if op == "=" {
			return rowVal == nil
		}
		if op == "!=" {
			return rowVal != nil
		}
	}
	if rowVal == nil {
		return false
	}

	// Try numeric comparison
	numRow, errRow := strconv.ParseFloat(strVal, 64)
	numFilter, errFilter := strconv.ParseFloat(filterVal, 64)

	isNumeric := errRow == nil && errFilter == nil

	switch op {
	case "=":
		if isNumeric {
			return numRow == numFilter
		}
		return strVal == filterVal
	case "!=":
		if isNumeric {
			return numRow != numFilter
		}
		return strVal != filterVal
	case ">":
		if isNumeric {
			return numRow > numFilter
		}
		return strVal > filterVal
	case "<":
		if isNumeric {
			return numRow < numFilter
		}
		return strVal < filterVal
	case ">=":
		if isNumeric {
			return numRow >= numFilter
		}
		return strVal >= filterVal
	case "<=":
		if isNumeric {
			return numRow <= numFilter
		}
		return strVal <= filterVal
	case "contains":
		return strings.Contains(strVal, filterVal)
	case "like":
		return likeMatch(strVal, filterVal)
	}
	return false
}

func likeMatch(value, pattern string) bool {
	v := []rune(strings.ToLower(value))
	p := []rune(strings.ToLower(pattern))

	if len(p) == 0 {
		return len(v) == 0
	}

	i, j := 0, 0
	star := -1
	match := 0

	for i < len(v) {
		switch {
		case j < len(p) && (p[j] == v[i] || p[j] == '_'):
			i++
			j++
		case j < len(p) && p[j] == '%':
			star = j
			match = i
			j++
		case star != -1:
			j = star + 1
			match++
			i = match
		default:
			return false
		}
	}

	for j < len(p) && p[j] == '%' {
		j++
	}

	return j == len(p)
}
