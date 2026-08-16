# carbon-report

A small, self-contained CLI tool that reads energy consumption records from a
CSV file and prints a CO2 emission report.

## What it does

Each input row describes one energy consumption event:

```
timestamp,source,amount,unit
2026-01-02 09:15,electricity,100,kWh
```

For every record the tool:

1. Validates the source (one of `electricity`, `natural_gas`, `gasoline`,
   `diesel`, `coal`) and that the unit matches the expected unit for that
   source.
2. Converts the amount to kg CO2 using a fixed emission factor per source
   (electricity 0.581, natural_gas 2.162, gasoline 2.31, diesel 2.68,
   coal 2.42).
3. Aggregates the results by source and by month and renders a report.

## Usage

```
go run . -input energy.csv
go run . -input energy.csv -format json
```

- `-input` : path to the CSV file (required). If missing or unreadable the
  tool prints usage to stderr and exits with code 2.
- `-format`: `text` (default) or `json`.

On invalid data the tool prints an error message to stderr and exits with
code 1. It never panics.

## Example

A sample file is provided at `example/energy.csv`. Run:

```
go run . -input example/energy.csv
```

## Internal packages

- `internal/parse`    — parse and validate CSV records.
- `internal/emission` — emission factors and per-record / total CO2 computation.
- `internal/report`   — aggregation (by source, by month) and rendering.
