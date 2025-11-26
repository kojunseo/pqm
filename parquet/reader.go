package parquet

import (
	"fmt"
	"strings"

	"github.com/xitongsys/parquet-go-source/local"
	"github.com/xitongsys/parquet-go/common"
	"github.com/xitongsys/parquet-go/reader"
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

	// Use ValueColumns to get the column names in order
	var headers []string
	var colPaths []string
	rootName := schemaHandler.GetRootInName()
	for _, col := range schemaHandler.ValueColumns {
		colPaths = append(colPaths, col)
		headers = append(headers, normalizeColumnHeader(col, rootName))
	}

	numRows := int(pr.GetNumRows())
	// Prepare columns data
	columnsData := make([][]interface{}, len(headers))

	for i, colPath := range colPaths {
		// Read column data
		// We need to know the type to allocate the slice?
		// ReadColumnByPath reads into a slice.
		// If we pass *[]interface{}, it might work if the library supports it.
		// Otherwise we might need to read as []interface{} directly?
		// The library usually expects a slice of specific type.
		// But let's try reading into []interface{}.

		// Actually, ReadColumnByPath might not support []interface{}.
		// Let's try to read into a slice of interface{} and see.
		// If not, we have to inspect the type in schema and allocate correct slice.

		// Let's inspect schema for type.
		// schemaHandler.SchemaElements has type info.
		// But mapping path to element is tricky.

		// Let's try ReadColumnByPath with []interface{} first.
		vals, _, _, err := pr.ReadColumnByPath(colPath, int64(numRows))
		if err != nil {
			return nil, headers, fmt.Errorf("failed to read column %s: %w", colPath, err)
		}
		columnsData[i] = vals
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
