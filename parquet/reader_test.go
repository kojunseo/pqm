package parquet

import (
	"testing"
	"time"

	"github.com/xitongsys/parquet-go/parquet"
	"github.com/xitongsys/parquet-go/types"
)

func TestNormalizeValue_INT96Timestamp(t *testing.T) {
	tm := time.Date(2023, 1, 2, 3, 4, 5, 0, time.UTC)
	raw := types.TimeToINT96(tm)
	se := &parquet.SchemaElement{Type: parquet.TypePtr(parquet.Type_INT96)}

	got := normalizeValue(raw, se)
	want := tm.Format(time.RFC3339Nano)

	if got != want {
		t.Fatalf("unexpected INT96 conversion. got %v (%T), want %s", got, got, want)
	}
}

func TestNormalizeValue_TimestampLogicalMicros(t *testing.T) {
	tm := time.Date(2020, 2, 3, 4, 5, 6, 7000, time.UTC)
	micros := tm.UnixNano() / int64(time.Microsecond)

	unit := &parquet.TimeUnit{MICROS: parquet.NewMicroSeconds()}
	se := &parquet.SchemaElement{
		Type:        parquet.TypePtr(parquet.Type_INT64),
		LogicalType: &parquet.LogicalType{TIMESTAMP: &parquet.TimestampType{IsAdjustedToUTC: true, Unit: unit}},
	}

	got := normalizeValue(micros, se)
	want := tm.Format(time.RFC3339Nano)

	if got != want {
		t.Fatalf("unexpected timestamp logical conversion. got %v, want %s", got, want)
	}
}

func TestNormalizeValue_TimeLogicalNanos(t *testing.T) {
	dur := 5*time.Hour + 6*time.Minute + 7*time.Second + 800*time.Millisecond
	unit := &parquet.TimeUnit{NANOS: parquet.NewNanoSeconds()}
	se := &parquet.SchemaElement{
		Type:        parquet.TypePtr(parquet.Type_INT64),
		LogicalType: &parquet.LogicalType{TIME: &parquet.TimeType{IsAdjustedToUTC: true, Unit: unit}},
	}

	got := normalizeValue(dur.Nanoseconds(), se)
	want := "05:06:07.8"

	if got != want {
		t.Fatalf("unexpected time logical conversion. got %v, want %s", got, want)
	}
}

func TestNormalizeValue_DecimalIntAndBytes(t *testing.T) {
	scale := int32(2)
	prec := int32(9)
	ct := parquet.ConvertedTypePtr(parquet.ConvertedType_DECIMAL)
	seInt := &parquet.SchemaElement{Type: parquet.TypePtr(parquet.Type_INT64), ConvertedType: ct, Scale: &scale, Precision: &prec}

	if got := normalizeValue(int64(-12345), seInt); got != "-123.45" {
		t.Fatalf("decimal int conversion mismatch. got %v", got)
	}

	rawBytes := []byte(types.StrIntToBinary("-12345", "BigEndian", 4, true))
	seBytes := &parquet.SchemaElement{Type: parquet.TypePtr(parquet.Type_FIXED_LEN_BYTE_ARRAY), ConvertedType: ct, Scale: &scale, Precision: &prec}
	if got := normalizeValue(rawBytes, seBytes); got != "-123.45" {
		t.Fatalf("decimal byte conversion mismatch. got %v", got)
	}
}

func TestReadParquetFile_Int96ColumnIsDecoded(t *testing.T) {
	rows, _, err := ReadParquetFile("../userdata.parquet")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("fixture userdata.parquet returned no rows")
	}

	val, ok := rows[0]["registration_dttm"]
	if !ok {
		t.Fatal("registration_dttm header missing")
	}

	if val != "2016-02-03T07:55:29Z" {
		t.Fatalf("registration_dttm not decoded, got %v", val)
	}
}
