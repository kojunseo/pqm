package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/xitongsys/parquet-go-source/local"
	"github.com/xitongsys/parquet-go/parquet"
	"github.com/xitongsys/parquet-go/writer"
)

type LargeDataSample struct {
	ID          int64  `parquet:"name=id, type=INT64"`
	Name        string `parquet:"name=name, type=BYTE_ARRAY, convertedtype=UTF8, encoding=PLAIN_DICTIONARY"`
	Description string `parquet:"name=description, type=BYTE_ARRAY, convertedtype=UTF8, encoding=PLAIN_DICTIONARY"`
	LargeText   string `parquet:"name=large_text, type=BYTE_ARRAY, convertedtype=UTF8, encoding=PLAIN_DICTIONARY"`
	Score       int32  `parquet:"name=score, type=INT32"`
}

func main() {
	fw, err := local.NewLocalFileWriter("test_large.parquet")
	if err != nil {
		log.Println("Can't create local file", err)
		return
	}

	pw, err := writer.NewParquetWriter(fw, new(LargeDataSample), 4)
	if err != nil {
		log.Println("Can't create parquet writer", err)
		return
	}

	pw.RowGroupSize = 128 * 1024 * 1024 //128M
	pw.CompressionType = parquet.CompressionCodec_SNAPPY

	// Create test data with varying sizes of large text
	num := 20
	for i := 0; i < num; i++ {
		// Generate increasingly large text content
		var largeText string
		switch {
		case i%4 == 0:
			// Very large text (10KB+)
			largeText = strings.Repeat(fmt.Sprintf("This is line %d with lots of repeated content. ", i), 200)
		case i%4 == 1:
			// Medium text (2KB)
			largeText = strings.Repeat(fmt.Sprintf("Medium sized text for row %d. ", i), 50)
		case i%4 == 2:
			// Small text
			largeText = fmt.Sprintf("Small text for row %d", i)
		default:
			// JSON-like large text
			largeText = fmt.Sprintf(`{"id": %d, "data": %s, "nested": {"field1": "value1", "field2": "value2", "array": [%s]}}`,
				i,
				strings.Repeat(`"x"`, 100),
				strings.Repeat(`"item",`, 50))
		}

		sample := LargeDataSample{
			ID:          int64(i),
			Name:        fmt.Sprintf("Record_%d", i),
			Description: fmt.Sprintf("This is the description for record number %d with some additional context", i),
			LargeText:   largeText,
			Score:       int32(50 + i*10),
		}

		if err = pw.Write(sample); err != nil {
			log.Println("Write error", err)
		}
	}

	if err = pw.WriteStop(); err != nil {
		log.Println("WriteStop error", err)
		return
	}
	log.Println("Write Finished - created test_large.parquet with large text values")
}
