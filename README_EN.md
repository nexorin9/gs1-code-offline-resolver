# GS1-Code-Offline-Resolver

Offline GS1 Code Parsing and Physical Reconciliation Tool

## Project Overview

In offline hospital ward or supply storage scenarios, scan medical supply traceability codes (GS1) to parse in-house circulation records and reconcile against physical inventory. Pure rule engine for parsing logic, Golang for high-performance CLI tool, runs offline, outputs reconciliation reports for IT audit. Weak LLM used only for edge-case summary descriptions.

## Features

- **GS1-128 Code Parsing**: Supports (01)GTIN, (10)Batch Number, (17)Expiry Date, (21)Serial Number and other Application Identifiers
- **GTIN Checksum Validation**: Luhn algorithm to ensure data validity
- **Multi-format Data Loading**: Supports Excel (.xlsx/.xls) and CSV formats
- **Supply Code Mapping**: Bidirectional mapping between HIS supply codes and GS1 GTIN
- **Smart Matching Engine**: Match by GTIN + Batch Number + Location, calculate discrepancies
- **Time Window Discrepancy Detection**: Attribute to possible field/standard/time window issues
- **Multiple Report Formats**: Color console output, CSV export, printer receipt

## Quick Start

### Installation

Download Windows binary:

```powershell
# Please download the latest version from GitHub Release page
```

### Usage

```powershell
# Parse a single GS1 code
gs1-code-offline-resolver.exe scan "(01)12345678901234(10)BATCH123(17)251231"

# Batch parse file
gs1-code-offline-resolver.exe scan --file scan_records.csv

# Execute reconciliation matching
gs1-code-offline-resolver.exe match --scan scan.csv --inventory inventory.csv --mapping mapping.csv

# Generate report
gs1-code-offline-resolver.exe report --input result.json --format console
gs1-code-offline-resolver.exe report --input result.json --format csv --output report.csv
```

## Command Reference

| Command | Description |
|---------|-------------|
| `scan` | Parse GS1 code |
| `match` | Execute scan record vs inventory matching |
| `report` | Generate discrepancy report |
| `health` | Health check |
| `version` | Show version info |

## Configuration

Configuration file supports YAML format, default lookup paths:
- `./config.yaml`
- `~/.gs1-resolver.yaml`

Environment variable overrides: `GS1_RESOLVER_LOG_LEVEL`, `GS1_RESOLVER_OUTPUT`

## Example Data

Example data located in `examples/` directory:
- `sample_scan_records.csv` - Scan record example
- `sample_inventory.csv` - Inventory ledger example
- `sample_mapping.csv` - Supply code mapping table
- `sample_config.yaml` - Configuration file example

## Output Description

### Discrepancy Types

| Type | Description |
|------|-------------|
| MISSING | Missing record - found in scan but not in inventory |
| BATCH_MISMATCH | Batch number mismatch |
| QUANTITY_DIFF | Quantity discrepancy |
| LOCATION_DIFF | Location discrepancy |
| NORMAL | Normal match |

### Time Window Discrepancy Attribution

- System delay
- Manual entry
- Cross-system timestamp sync issues

## Tech Stack

- Golang 1.21+
- Pure rule engine (no LLM in core path)
- excelize (Excel processing)
- cobra (CLI framework)

## Directory Structure

```
gs1-code-offline-resolver/
├── cmd/              # CLI commands
├── internal/
│   ├── config/       # Configuration management
│   ├── loader/       # Data loading
│   ├── logger/       # Logging system
│   ├── mapper/       # Supply code mapping
│   ├── matcher/      # Matching engine
│   ├── parser/       # GS1 parser
│   └── report/       # Report generation
├── examples/         # Example data
├── main.go           # Entry point
└── README.md
```

## FAQ

**Q: What GS1 code formats are supported?**
A: Supports GS1-128, EAN-13, UPC-A and other mainstream formats.

**Q: How to handle encoding issues?**
A: Auto-detects UTF-8 and GBK encoding.

**Q: Is network connectivity required?**
A: Designed for offline operation, no network connection required.

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
