# Blood Chain Sentinel — Cold Chain Break Alert Card

Correlates blood bank temperature monitoring IoT data with HIS transfusion execution records to detect chain break events where temperature anomalies occurred but blood bags were still transfused, generating cold chain conduction cards that mark responsible nodes.

## Project Overview

**Core Functionality**: Real-time monitoring of transfusion cold chain, detecting break events between temperature anomalies and transfusion execution, generating visual conduction cards that mark responsible nodes (blood bank / transport / ward).

**Tech Stack**:
- Golang (core inference engine + API service)
- TypeScript/React (web frontend)
- WeChat Work card notifications (alert push)

**Target Users**: Blood bank IT department, nursing department, medical affairs department, quality control office

## System Architecture

```
IoT Temperature Sensor → Golang Inference Engine ← HIS Transfusion Records
                              ↓
                 Cold Chain Conduction Card + API + WebUI
                              ↓
                   WeChat Work Bot Push
```

## Core Modules

1. **IoT Data Ingestion**: Read real-time data from temperature monitoring devices/platforms
2. **HIS Data Ingestion**: Read transfusion execution records from hospital information system
3. **Cold Chain Correlation Engine**: Correlate temperature anomalies with transfusion events, detect breaks
4. **Cold Chain Conduction Card Generation**: Render temperature curves, break nodes, responsibility hints
5. **API Service**: Provide alert queries, conduction card queries, statistics interfaces
6. **Web Frontend**: Alert list, conduction card details, statistics dashboard
7. **WeChat Work Push**: Alert card messages pushed to group bots

## Quick Start

### Prerequisites

- Go >= 1.21
- Node.js >= 18
- npm >= 9

### Installation

```bash
# Clone the project
git clone <repo>
cd blood-chain-sentinel

# Install Golang dependencies
go mod download

# Install frontend dependencies
cd frontend
npm install
cd ..
```

### Configuration

Copy `.env.example` to `.env` and fill in the actual values:

```bash
cp .env.example .env
```

### Running

```bash
# Start API server
go run cmd/server/main.go

# Start frontend dev server (another terminal)
cd frontend
npm run dev
```

### Using CLI

```bash
# View alert list
go run cmd/cli/main.go alerts --severity critical

# View blood bag conduction card
go run cmd/cli/main.go card --bag-id BAG001

# Export alerts
go run cmd/cli/main.go export --format json --output alerts.json
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/alerts | Query alert list |
| GET | /api/alerts/:id | Query single alert |
| GET | /api/cards/:bag_id | Query blood bag conduction card |
| GET | /api/stats | Query statistics |
| POST | /api/query | Advanced combined query |
| GET | /api/export/alerts | Export alerts (json/csv/pdf) |

## Command Line Tool

```bash
# Alert list
alerts --type chain_break --severity critical --date 2024-01-01

# Conduction card query
card --bag-id BAG001

# Statistics summary
stats

# Export
export --format json --output ./alerts.json
```

## Sample Data

Sample data is located in `data/` directory:
- `sample_temperature_records.json`: Temperature monitoring data
- `sample_transfusion_records.json`: Transfusion execution records
- `sample_blood_products.json`: Blood bag basic information

## Temperature Thresholds

| Blood Component | Storage Temperature | Unit |
|----------------|---------------------|------|
| Red Blood Cells | 2-6°C | °C |
| Plasma | <-18°C | °C |
| Platelets | 20-24°C | °C |

## Alert Types

- **CHAIN_BREAK**: Cold chain break (temperature anomaly but blood bag still transfused)
- **UNDELIVERED**: Blood bag out of stock exceeds threshold without execution (accumulation risk)
- **TEMPERATURE_ANOMALY**: Temperature anomaly (not yet at break level)

## Project Structure

```
blood-chain-sentinel/
├── cmd/
│   ├── server/          # API service entry point
│   └── cli/             # CLI tool entry point
├── internal/
│   ├── models/          # Data models
│   ├── engine/           # Inference engine
│   ├── iot/              # IoT data ingestion
│   ├── his/              # HIS data ingestion
│   ├── bloodbank/        # Blood bank data ingestion
│   ├── wx/               # WeChat Work push
│   ├── scheduler/       # Polling scheduler
│   ├── store/            # Persistence
│   ├── sensitive/        # Data desensitization
│   ├── exporter/         # Data export
│   └── config/           # Configuration management
├── data/                 # Sample data
├── frontend/             # React frontend
├── go.mod
├── package.json
└── README.md
```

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
