import polars as pl

test_df = pl.DataFrame({
    "student": ["a", "b", "c"],
    "is_good": [True, True, True],
    "age": [20, 21, 22],
})

test_df.write_parquet("test.parquet")
