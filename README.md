# pqm - Parquet Manager

**pqm** is a powerful, interactive Terminal User Interface (TUI) for exploring and analyzing Parquet files directly from your command line. Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), it offers a seamless and responsive experience for data engineers and developers.

![Main View](img/main.png)

## Features

- **Interactive Table View**: Browse your Parquet data with ease.
- **Advanced Filtering**: Filter data using SQL-like conditions (`=`, `>`, `<`, `contains`, etc.) and logical operators (`&`, `|`).
- **Global Search**: Quickly find rows containing specific text across all columns.
- **Column Sorting**: Click on column headers to sort data in ascending or descending order.
- **Row Details**: Inspect specific rows in a detailed key-value view.
- **Horizontal Scrolling**: Handle wide datasets with many columns effortlessly.
- **Mouse Support**: Full mouse support for scrolling and sorting.

## Installation

### From Binary

Download the latest release for your OS and architecture from the [Releases](https://github.com/gojunseo/parquet-opener/releases) page.

**macOS / Linux:**

1. Download the archive (e.g., `pqm_Darwin_arm64.tar.gz`).
2. Extract the binary:
   ```bash
   tar -xzf pqm_Darwin_arm64.tar.gz
   ```
3. Move it to your path:
   ```bash
   mv pqm /usr/local/bin/
   ```
4. Verify installation:
   ```bash
   pqm --version
   ```

### From Source

Ensure you have [Go](https://go.dev/) installed (1.24+ recommended).

```bash
go install github.com/gojunseo/parquet-opener@latest
# or clone and build
git clone https://github.com/gojunseo/parquet-opener.git
cd parquet-opener
go build -o pqm
```

## Usage

Simply run `pqm` with the path to your Parquet file:

```bash
pqm data.parquet
```

## Key Bindings

| Key | Action |
| :--- | :--- |
| `↑` / `↓` | Navigate rows |
| `Left` / `Right` | Scroll columns horizontally |
| `f` / `b` | Page Down / Page Up |
| `g` | Go to top |
| `/` | Open Filter input |
| `Enter` | Apply filter |
| `Esc` | Reset filter / Back to table |
| `d` | View row details |
| `q` / `Ctrl+C` | Quit |

## Filtering Guide

`pqm` supports a powerful filtering syntax to help you find exactly what you need.

### Global Search
Type any text to search across all columns:
```
error
```

### Column Filtering
Filter by specific columns using operators:
- **Equality**: `id=123`, `status=active`
- **Inequality**: `status!=deleted`
- **Comparison**: `age>25`, `price<=100.50`
- **Contains**: `name contains John`

### Logical Operators
Combine multiple conditions using `&` (AND) and `|` (OR):
```
status=active & age>20
category=A | category=B
price>100 & status=active | priority=high
```
*(Note: `|` (OR) has lower precedence than `&` (AND), so `a&b|c` is evaluated as `(a AND b) OR c`)*

## Screenshots

### Filter View
![Filter View](img/filter.png)

### Detail View
![Detail View](img/detail.png)
