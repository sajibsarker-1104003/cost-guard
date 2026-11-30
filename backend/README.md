# Cost Guard – Backend (Go)

Lightweight AWS cost anomaly + waste detection API.

## Quick start

```bash
cp .env.example .env
# edit .env if needed

go mod tidy
go run ./cmd/server
```

Server starts on `:8080`.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/api/v1/dashboard` | Full dashboard payload |
| GET | `/api/v1/costs/summary` | Current + projected spend |
| GET | `/api/v1/costs/breakdown` | Service-level breakdown |
| GET | `/api/v1/anomalies` | Detected cost anomalies |
| GET | `/api/v1/waste` | Idle / waste resources |
| GET | `/api/v1/recommendations` | Fix suggestions + CLI/Terraform |
| POST | `/api/v1/alerts/test` | Send test Slack message |

## Real AWS mode

Set `ENABLE_REAL_AWS=true` and provide credentials (env, profile, or IAM role).

Required IAM permissions (minimum):

- `ce:GetCostAndUsage`
- `ce:GetCostAndUsageWithResources`
- `ec2:DescribeInstances`, `ec2:DescribeVolumes`, `ec2:DescribeAddresses`
- `rds:DescribeDBInstances`
- (later) CloudWatch metrics for CPU/utilization

## Notes

- Default mode uses realistic mock data so you can develop the frontend without AWS credentials.
- Slack webhook is optional; test endpoint returns clear error if missing.
