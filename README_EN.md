# Department Consumable Consumption Audit and Co-signature Workflow System

## Project Overview

A three-way data attribution engine combined with a multi-role co-signature state machine and web interface, designed to solve the audit and co-signature issues of departmental consumable consumption.

## Features

- **Three-way Data Attribution Engine**: HIS/HRP/Secondary warehouse three-channel data comparison, automatically identifying difference types (claimed but not consumed / billing errors / inventory discrepancies / returns not processed)
- **Multi-role Co-signature State Machine**: Supports workflow transitions from Pending Submission → Department Confirmed → Medical Insurance Co-signed → Finance Reviewed
- **Web Interface**: Difference ledger display, audit reports, co-signature confirmation, objection appeals
- **PDF Report Generation**: Pure Go implementation, no external dependencies
- **CSV Ledger Export**: Supports UTF-8 BOM format compatible with Excel
- **Enterprise WeChat Webhook Notifications**: Automatic push for co-signature status changes

## Technical Architecture

- **Backend**: Golang (data attribution engine, PDF generation, CLI)
- **Frontend**: TypeScript + native HTML/CSS/JS (no external framework dependencies)
- **Data Channel**: JSON files for data exchange between Go and TS

## Quick Start

### Prerequisites

- Go 1.21+
- Node.js 18+

### Installation

```bash
# Clone the project
git clone <repository-url>
cd consumable-audit-cosign

# Install Go dependencies
go mod tidy

# Install Node dependencies
npm install

# Install TypeScript
npm install -D typescript ts-node @types/node
```

### Generate Sample Data

```bash
go run src/data/mock_data.go
```

### Run Attribution Analysis

```bash
go run src/main.go \
  --his-csv data/his_consume_sample.csv \
  --hrp-csv data/hrp_out_sample.csv \
  --dept-csv data/dept_stock_sample.csv \
  --mapper-csv data/mapper_sample.csv \
  --output-json output/attribution_result.json
```

### Start Web Server

```bash
npx tsc
node dist/cosign/server.js
```

Access http://127.0.0.1:8080

## Directory Structure

```
consumable-audit-cosign/
├── src/
│   ├── data/           # Data parsing and mapping
│   ├── engine/         # Three-way comparison and attribution engine
│   ├── output/         # PDF and CSV output
│   └── cosign/         # Co-signature state machine and Web
├── data/               # Sample data
├── output/             # Attribution results output
└── README.md
```

## Configuration

### Environment Variables

- `PORT`: Web server port (default 8080)
- `WEBHOOK_URL`: Enterprise WeChat Webhook address
- `PILOT_MODE_ENABLED`: Whether to enable department pilot mode (true/false, default true)
- `PILOT_DEPT_IDS`: List of pilot department IDs, comma-separated (e.g., DEPT001,DEPT002)

### Department Pilot Mode

Enables the co-signature workflow only for specific departments. Non-pilot departments only display audit reports without triggering the co-signature process.

**Configuration Example**:

```bash
# Enable co-signature workflow only for DEPT001 and DEPT002
export PILOT_MODE_ENABLED=true
export PILOT_DEPT_IDS=DEPT001,DEPT002

# Disable pilot mode, enable co-signature workflow for all departments
export PILOT_MODE_ENABLED=false
```

**API Endpoints**:

- `GET /cosign/pilot-status` - Get current pilot mode configuration
- `GET /cosign/pilot-depts` - Get list of pilot departments

## Demo Path

1. Generate sample data: `go run src/data/mock_data.go`
2. Run attribution analysis: see command above
3. Start Web server: `node dist/cosign/server.js`
4. Access http://127.0.0.1:8080 to view the difference ledger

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
