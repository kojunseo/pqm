package parquet

import (
	"fmt"
	"math/big"
	"reflect"
	"strings"
	"time"

	"github.com/xitongsys/parquet-go-source/local"
	"github.com/xitongsys/parquet-go/common"
	"github.com/xitongsys/parquet-go/parquet"
	"github.com/xitongsys/parquet-go/reader"
	"github.com/xitongsys/parquet-go/schema"
	"github.com/xitongsys/parquet-go/types"
)

// ReadParquetFile reads a parquet file and returns the data as a slice of maps and the column headers.
func ReadParquetFile(path string) ([]map[string]interface{}, []string, error) {
	fr, err := local.NewLocalFileReader(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer fr.Close()

	pr, err := reader.NewParquetReader(fr, nil, 4)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create parquet reader: %w", err)
	}
	defer pr.ReadStop()

	// Get column names from schema
	schemaHandler := pr.SchemaHandler
	if schemaHandler == nil {
		return nil, nil, fmt.Errorf("schema handler is nil")
	}

	colPaths, headerPaths, schemaIndexes := valueColumnPaths(schemaHandler)
	headers := make([]string, len(headerPaths))
	rootExName := schemaHandler.GetRootExName()
	rootInName := schemaHandler.GetRootInName()
	for i, col := range headerPaths {
		headers[i] = normalizeColumnHeader(col, rootExName)

		parts := common.StrToPath(col)
		if len(parts) > 0 {
			parts[0] = rootInName
		}
		colPath := common.PathToStr(parts)
		colPaths[i] = colPath

		idx := int32(schemaIndexes[i])
		schemaHandler.MapIndex[colPath] = idx
		schemaHandler.IndexMap[idx] = colPath
		schemaHandler.InPathToExPath[colPath] = col
		schemaHandler.ExPathToInPath[col] = colPath
	}
	schemaHandler.ValueColumns = colPaths

	for _, rowGroup := range pr.Footer.GetRowGroups() {
		columns := rowGroup.GetColumns()
		for i := 0; i < len(columns) && i < len(colPaths); i++ {
			pathParts := common.StrToPath(colPaths[i])
			if len(pathParts) <= 1 {
				continue
			}
			columns[i].MetaData.PathInSchema = pathParts[1:]
		}
	}

	numRows := int(pr.GetNumRows())
	// Prepare columns data
	columnsData := make([][]interface{}, len(headers))

	for i, colPath := range colPaths {
		vals, _, _, err := pr.ReadColumnByPath(colPath, int64(numRows))
		if err != nil {
			return nil, headers, fmt.Errorf("failed to read column %s: %w", colPath, err)
		}
		se := schemaHandler.SchemaElements[schemaIndexes[i]]
		columnsData[i] = normalizeColumnValues(vals, se)
	}

	// Transpose to rows
	rows := make([]map[string]interface{}, numRows)
	for i := 0; i < numRows; i++ {
		rows[i] = make(map[string]interface{})
		for j, header := range headers {
			if i < len(columnsData[j]) {
				rows[i][header] = columnsData[j][i]
			}
		}
	}

	return rows, headers, nil
}

func valueColumnPaths(sh *schema.SchemaHandler) ([]string, []string, []int) {
	schemas := sh.SchemaElements
	if len(schemas) == 0 {
		return nil, nil, nil
	}

	inPaths := make([]string, 0, len(sh.ValueColumns))
	exPaths := make([]string, 0, len(sh.ValueColumns))
	indices := make([]int, 0, len(sh.ValueColumns))

	ln := int32(len(schemas))
	var pos int32
	stack := make([][2]int32, 0)
	for pos < ln || len(stack) > 0 {
		if len(stack) == 0 || stack[len(stack)-1][1] > 0 {
			if len(stack) > 0 {
				stack[len(stack)-1][1]--
			}
			item := [2]int32{pos, schemas[pos].GetNumChildren()}
			stack = append(stack, item)
			pos++
		} else {
			topIndex := stack[len(stack)-1][0]
			if schemas[topIndex].GetNumChildren() == 0 {
				inPath := make([]string, 0, len(stack))
				exPath := make([]string, 0, len(stack))
				for i := 0; i < len(stack); i++ {
					idx := stack[i][0]
					inPath = append(inPath, sh.Infos[idx].InName)
					exPath = append(exPath, sh.Infos[idx].ExName)
				}
				inPaths = append(inPaths, common.PathToStr(inPath))
				exPaths = append(exPaths, common.PathToStr(exPath))
				indices = append(indices, int(topIndex))
			}
			stack = stack[:len(stack)-1]
		}
	}

	return inPaths, exPaths, indices
}

func normalizeColumnHeader(path string, root string) string {
	parts := common.StrToPath(path)
	if len(parts) > 0 {
		if root != "" && strings.EqualFold(parts[0], root) {
			parts = parts[1:]
		} else if strings.EqualFold(parts[0], "parquet_go_root") || strings.EqualFold(parts[0], "root") {
			parts = parts[1:]
		}
	}

	if len(parts) == 0 {
		return path
	}

	return strings.Join(parts, ".")
}

func normalizeColumnValues(values []interface{}, se *parquet.SchemaElement) []interface{} {
	if se == nil {
		return values
	}

	normalized := make([]interface{}, len(values))
	for i, v := range values {
		normalized[i] = normalizeValue(v, se)
	}
	return normalized
}

func normalizeValue(value interface{}, se *parquet.SchemaElement) interface{} {
	v := derefPointer(value)
	if v == nil || se == nil || se.Type == nil {
		return v
	}

	// Prefer logical types over converted types when present.
	if se.LogicalType != nil {
		if ts := se.LogicalType.GetTIMESTAMP(); ts != nil {
			return formatTimestampLogical(v, ts)
		}
		if tm := se.LogicalType.GetTIME(); tm != nil {
			return formatTimeLogical(v, tm)
		}
		if se.LogicalType.DATE != nil {
			return formatDateValue(v)
		}
		if dec := se.LogicalType.GetDECIMAL(); dec != nil {
			return formatDecimalValue(v, int(dec.Scale), se)
		}
		if se.LogicalType.STRING != nil || se.LogicalType.JSON != nil || se.LogicalType.BSON != nil || se.LogicalType.UUID != nil || se.LogicalType.ENUM != nil {
			return asStringValue(v)
		}
	}

	if se.ConvertedType != nil {
		switch *se.ConvertedType {
		case parquet.ConvertedType_UTF8, parquet.ConvertedType_JSON, parquet.ConvertedType_BSON, parquet.ConvertedType_ENUM:
			return asStringValue(v)
		case parquet.ConvertedType_DATE:
			return formatDateValue(v)
		case parquet.ConvertedType_TIME_MILLIS:
			return formatTimeDuration(v, time.Millisecond)
		case parquet.ConvertedType_TIME_MICROS:
			return formatTimeDuration(v, time.Microsecond)
		case parquet.ConvertedType_TIMESTAMP_MILLIS:
			return formatTimestampWithDuration(v, time.Millisecond)
		case parquet.ConvertedType_TIMESTAMP_MICROS:
			return formatTimestampWithDuration(v, time.Microsecond)
		case parquet.ConvertedType_DECIMAL:
			return formatDecimalValue(v, 0, se)
		}
	}

	if *se.Type == parquet.Type_INT96 {
		return formatINT96Value(v)
	}

	return v
}

func derefPointer(value interface{}) interface{} {
	if value == nil {
		return nil
	}
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return nil
		}
		return rv.Elem().Interface()
	}
	return value
}

func asStringValue(v interface{}) interface{} {
	switch t := v.(type) {
	case nil:
		return nil
	case string:
		return t
	case []byte:
		return string(t)
	default:
		return v
	}
}

func formatTimestampLogical(v interface{}, ts *parquet.TimestampType) interface{} {
	if ts == nil {
		return v
	}
	return formatTimestampWithDuration(v, timeUnitToDuration(ts.Unit))
}

func formatTimeLogical(v interface{}, tm *parquet.TimeType) interface{} {
	if tm == nil {
		return v
	}
	return formatTimeDuration(v, timeUnitToDuration(tm.Unit))
}

func formatTimestampWithDuration(v interface{}, unit time.Duration) interface{} {
	raw, ok := toInt64(v)
	if !ok {
		return v
	}
	ts := time.Unix(0, raw*int64(unit)).UTC()
	return ts.Format(time.RFC3339Nano)
}

func formatTimeDuration(v interface{}, unit time.Duration) interface{} {
	raw, ok := toInt64(v)
	if !ok {
		return v
	}
	dur := time.Duration(raw) * unit
	return formatTimeOfDay(dur)
}

func formatTimeOfDay(dur time.Duration) string {
	negative := dur < 0
	if negative {
		dur = -dur
	}

	hours := dur / time.Hour
	dur -= hours * time.Hour
	mins := dur / time.Minute
	dur -= mins * time.Minute
	secs := dur / time.Second
	nanos := dur - secs*time.Second

	if nanos == 0 {
		if negative {
			return fmt.Sprintf("-%02d:%02d:%02d", hours, mins, secs)
		}
		return fmt.Sprintf("%02d:%02d:%02d", hours, mins, secs)
	}

	frac := fmt.Sprintf("%09d", nanos)
	frac = strings.TrimRight(frac, "0")

	if negative {
		return fmt.Sprintf("-%02d:%02d:%02d.%s", hours, mins, secs, frac)
	}
	return fmt.Sprintf("%02d:%02d:%02d.%s", hours, mins, secs, frac)
}

func formatDateValue(v interface{}) interface{} {
	days, ok := toInt64(v)
	if !ok {
		return v
	}
	t := time.Unix(days*24*60*60, 0).UTC()
	return t.Format("2006-01-02")
}

func formatDecimalValue(v interface{}, scaleOverride int, se *parquet.SchemaElement) interface{} {
	scale := scaleOverride

	if scale <= 0 && se != nil && se.LogicalType != nil && se.LogicalType.DECIMAL != nil {
		scale = int(se.LogicalType.DECIMAL.Scale)
	}
	if scale <= 0 && se != nil && se.Scale != nil {
		scale = int(se.GetScale())
	}
	if scale < 0 {
		scale = 0
	}

	switch t := v.(type) {
	case int32:
		return decimalBigToString(big.NewInt(int64(t)), scale)
	case int64:
		return decimalBigToString(big.NewInt(t), scale)
	case string:
		return decimalBytesToString([]byte(t), scale)
	case []byte:
		return decimalBytesToString(t, scale)
	default:
		return v
	}
}

func decimalBytesToString(data []byte, scale int) string {
	if len(data) == 0 {
		return ""
	}

	negative := data[0]&0x80 != 0
	b := new(big.Int).SetBytes(data)
	if negative {
		// Two's complement to signed.
		bitLen := uint(len(data) * 8)
		max := new(big.Int).Lsh(big.NewInt(1), bitLen)
		b.Sub(b, max)
	}

	return decimalBigToString(b, scale)
}

func decimalBigToString(num *big.Int, scale int) string {
	if num == nil {
		return ""
	}

	negative := num.Sign() < 0
	if negative {
		num = new(big.Int).Abs(num)
	}

	if scale == 0 {
		if negative {
			return "-" + num.String()
		}
		return num.String()
	}

	scaleFactor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	intPart := new(big.Int).Quo(num, scaleFactor)
	fracPart := new(big.Int).Mod(num, scaleFactor)

	frac := fracPart.Text(10)
	if len(frac) < scale {
		frac = strings.Repeat("0", scale-len(frac)) + frac
	}
	frac = strings.TrimRight(frac, "0")

	result := intPart.String()
	if frac != "" {
		result += "." + frac
	}
	if negative && result != "" && result != "0" {
		result = "-" + result
	}
	return result
}

func formatINT96Value(v interface{}) interface{} {
	switch t := v.(type) {
	case string:
		return types.INT96ToTime(t).Format(time.RFC3339Nano)
	case []byte:
		return types.INT96ToTime(string(t)).Format(time.RFC3339Nano)
	default:
		return v
	}
}

func timeUnitToDuration(unit *parquet.TimeUnit) time.Duration {
	switch {
	case unit != nil && unit.IsSetNANOS():
		return time.Nanosecond
	case unit != nil && unit.IsSetMICROS():
		return time.Microsecond
	default:
		return time.Millisecond
	}
}

func toInt64(v interface{}) (int64, bool) {
	switch t := v.(type) {
	case int:
		return int64(t), true
	case int32:
		return int64(t), true
	case int64:
		return t, true
	default:
		return 0, false
	}
}
