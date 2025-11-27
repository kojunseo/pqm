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

Download the latest release for your OS and architecture from the [Releases](https://github.com/kojunseo/pqm/releases) page.

#### macOS

**Apple Silicon (M1/M2/M3)**
```bash
curl -L -o pqm.tar.gz https://github.com/kojunseo/pqm/releases/latest/download/pqm_Darwin_arm64.tar.gz
tar -xvf pqm.tar.gz
sudo mv pqm /usr/local/bin/
rm pqm.tar.gz
```

**Intel**
```bash
curl -L -o pqm.tar.gz https://github.com/kojunseo/pqm/releases/latest/download/pqm_Darwin_x86_64.tar.gz
tar -xvf pqm.tar.gz
sudo mv pqm /usr/local/bin/
rm pqm.tar.gz
```

#### Linux (Ubuntu/Debian)

```bash
curl -L -o pqm.tar.gz https://github.com/kojunseo/pqm/releases/latest/download/pqm_Linux_x86_64.tar.gz
tar -xvf pqm.tar.gz
sudo mv pqm /usr/local/bin/
rm pqm.tar.gz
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
| `c` | Edit columns (hidden, sort) |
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
- **WildCard**: `name like %J`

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
