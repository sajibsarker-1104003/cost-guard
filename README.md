# Cost Guard

**Multi-cloud cost optimization dashboard for early-stage SaaS teams.**

Detect waste, cost anomalies, and get actionable fixes across **AWS · Azure · GCP** — without hiring a full-time DevOps engineer.

[![Live Demo](https://img.shields.io/badge/Live%20Demo-cost--guard--rho.vercel.app-black?style=for-the-badge)](https://cost-guard-rho.vercel.app)
[![API](https://img.shields.io/badge/API-Railway-0B0D0E?style=for-the-badge)](https://cost-guard-backend-production.up.railway.app/health)
[![GitHub](https://img.shields.io/badge/GitHub-sajibsarker--1104003%2Fcost--guard-181717?style=for-the-badge&logo=github)](https://github.com/sajibsarker-1104003/cost-guard)

---

## Live links

| Resource | URL |
|----------|-----|
| **Frontend (Demo)** | https://cost-guard-rho.vercel.app |
| **Backend API** | https://cost-guard-backend-production.up.railway.app |
| **Health check** | https://cost-guard-backend-production.up.railway.app/health |
| **Swagger docs** | https://cost-guard-backend-production.up.railway.app/swagger/index.html |
| **Repository** | https://github.com/sajibsarker-1104003/cost-guard |

> Demo runs in **mock data mode** by default — no cloud credentials required.

---

## Features

- **Multi-cloud** — AWS, Azure, and GCP behind one common provider interface  
- **Cost overview** — current spend, projected month-end, per-cloud breakdown  
- **Waste detection** — idle VMs/instances, unattached disks, unused IPs, over-provisioned DBs  
- **Anomaly signals** — spend spikes with severity and suggestions  
- **Recommendations** — CLI commands and Terraform-style snippets  
- **Cloud filter UX** — All / AWS / Azure / GCP  
- **Settings** — enable/disable clouds and configure connection fields (browser localStorage for MVP)  
- **Swagger** — interactive API documentation  

---

## Architecture

```
┌─────────────┐   ┌─────────────┐   ┌─────────────┐
│     AWS     │   │    Azure    │   │     GCP     │
│ Cost + Waste│   │ Cost + Waste│   │ Cost + Waste│
└──────┬──────┘   └──────┬──────┘   └──────┬──────┘
       │                 │                 │
       └─────────────────┼─────────────────┘
                         ▼
              ┌─────────────────────┐
              │  CloudProvider API  │  ← Go interface
              │  CostService (agg)  │
              └──────────┬──────────┘
                         ▼
              ┌─────────────────────┐
              │  Gin REST + Swagger │
              └──────────┬──────────┘
                         ▼
              ┌─────────────────────┐
              │  Next.js Dashboard  │
              │  Filter + Settings  │
              └─────────────────────┘
```

### Stack

| Layer | Tech |
|-------|------|
| Backend | Go 1.22, Gin, AWS SDK v2, Swagger (swaggo) |
| Frontend | Next.js 14 (App Router), TypeScript, Tailwind CSS |
| Deploy | Railway (API), Vercel (UI) |
| Design | Provider pattern for multi-cloud extensibility |

---

## Project structure

```
cost-guard/
├── backend/
│   ├── cmd/server/main.go          # HTTP server + Swagger
│   ├── docs/                       # Generated Swagger specs
│   ├── internal/
│   │   ├── config/                 # Env config
│   │   ├── handlers/               # HTTP handlers
│   │   ├── provider/
│   │   │   ├── provider.go         # Common interface + models
│   │   │   ├── aws/                # AWS implementation
│   │   │   ├── azure/              # Azure (mock-ready)
│   │   │   └── gcp/                # GCP (mock-ready)
│   │   └── services/               # Aggregation + alerts
│   ├── go.mod / go.sum
│   └── .env.example
└── frontend/
    ├── src/app/                    # Dashboard + Settings pages
    ├── src/components/             # UI (filter, tables, cards)
    └── src/lib/                    # API client + cloud settings
```

---

## Quick start (local)

### Prerequisites

- Go 1.22+
- Node.js 18+
- npm

### Backend

```bash
cd backend
cp .env.example .env
# Keep ENABLE_REAL_AWS=false for mock data

go mod tidy
go run ./cmd/server
```

- API: http://localhost:8080  
- Swagger: http://localhost:8080/swagger/index.html  
- Health: http://localhost:8080/health  

### Frontend

```bash
cd frontend
cp .env.local.example .env.local
# NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1

npm install
npm run dev
```

Open http://localhost:3000

---

## Environment variables

### Backend (`backend/.env`)

```env
PORT=8080

# AWS
ENABLE_REAL_AWS=false
AWS_REGION=us-east-1
# AWS_ACCESS_KEY_ID=
# AWS_SECRET_ACCESS_KEY=

# Azure / GCP toggles (mock data when real APIs not wired)
ENABLE_AZURE=true
ENABLE_GCP=true

# Optional alerts
SLACK_WEBHOOK_URL=

ANOMALY_THRESHOLD=30
IDLE_DAYS_THRESHOLD=7
```

### Frontend (`frontend/.env.local`)

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

Production example:

```env
NEXT_PUBLIC_API_URL=https://cost-guard-backend-production.up.railway.app/api/v1
```

---

## API overview

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/api/v1/dashboard` | Aggregated multi-cloud dashboard |
| GET | `/api/v1/costs/summary` | Per-provider cost summaries |
| GET | `/api/v1/costs/breakdown` | Service-level breakdown |
| GET | `/api/v1/anomalies` | Cost anomalies |
| GET | `/api/v1/waste` | Idle / waste resources |
| GET | `/api/v1/recommendations` | Optimization suggestions |
| POST | `/api/v1/alerts/test` | Test Slack webhook |

Full interactive docs: **[/swagger/index.html](https://cost-guard-backend-production.up.railway.app/swagger/index.html)**

---

## Deploy

### Backend (Railway CLI)

```bash
npm install -g @railway/cli
railway login

cd backend
railway init
railway variables set PORT=8080 ENABLE_REAL_AWS=false ENABLE_AZURE=true ENABLE_GCP=true
railway up
railway domain
```

### Frontend (Vercel CLI)

```bash
npm install -g vercel
cd frontend
vercel login
vercel env add NEXT_PUBLIC_API_URL production
# paste: https://<your-railway-domain>/api/v1
vercel --prod
```

---

## Adding a new cloud provider

1. Implement `provider.CloudProvider` in `internal/provider/<name>/`
2. Register it in `services/cost_service.go`
3. Dashboard and filters pick it up automatically

```go
type CloudProvider interface {
    Name() string
    GetCostSummary(ctx context.Context) (*CostSummary, error)
    GetCostBreakdown(ctx context.Context) (*CostBreakdown, error)
    GetAnomalies(ctx context.Context) ([]Anomaly, error)
    GetWasteResources(ctx context.Context) ([]WasteResource, error)
    GetRecommendations(ctx context.Context) ([]Recommendation, error)
}
```

---

## Roadmap

- [x] Multi-cloud provider interface (AWS / Azure / GCP)
- [x] Mock data mode for demos
- [x] Dashboard + cloud filter + Settings UX
- [x] Swagger API docs
- [x] Live deploy (Railway + Vercel)
- [ ] Real Azure Cost Management API
- [ ] Real GCP Cloud Billing API
- [ ] Auth (Clerk / Auth0) for multi-tenant accounts
- [ ] Slack / email alert pipelines in production
- [ ] Terraform modules for one-click infra

---

## Author

**Sajib Sarker**  
GitHub: [sajibsarker-1104003](https://github.com/sajibsarker-1104003)

---

## License

MIT — use freely for learning, portfolio, and commercial projects.
