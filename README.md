# Cost Guard

AWS Cost Anomaly Detection + Waste Finder for early-stage SaaS teams (5–20 people) who don't have a dedicated DevOps person.

**Stack**
- Backend: Go (Gin) + AWS SDK v2
- Frontend: Next.js 14 (App Router) + Tailwind
- Infra (later): Terraform

## Project structure

```
cost-guard/
├── backend/          # Go API
│   ├── cmd/server/
│   ├── internal/
│   │   ├── config/
│   │   ├── handlers/
│   │   ├── models/
│   │   └── services/
│   ├── .env.example
│   └── Makefile
└── frontend/         # Next.js dashboard
    ├── src/app/
    ├── src/components/
    └── src/lib/
```

## Run locally (mock mode – no AWS needed)

### 1. Backend
```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/server
# → http://localhost:8080
```

### 2. Frontend
```bash
cd frontend
cp .env.local.example .env.local
npm install
npm run dev
# → http://localhost:3000
```

Dashboard will load rich mock data so you can develop UI without AWS credentials.

## Enable real AWS

1. In `backend/.env`:
   ```
   ENABLE_REAL_AWS=true
   AWS_REGION=us-east-1
   ```
2. Provide credentials (any of these):
   - `AWS_ACCESS_KEY_ID` + `AWS_SECRET_ACCESS_KEY`
   - Named profile via `AWS_PROFILE`
   - IAM role (if running on EC2/ECS/Lambda)

3. Minimum IAM policy needed for Cost Explorer + basic waste detection:
   ```json
   {
     "Version": "2012-10-17",
     "Statement": [
       {
         "Effect": "Allow",
         "Action": [
           "ce:GetCostAndUsage",
           "ce:GetCostAndUsageWithResources",
           "ce:GetDimensionValues",
           "ec2:DescribeInstances",
           "ec2:DescribeVolumes",
           "ec2:DescribeAddresses",
           "rds:DescribeDBInstances",
           "cloudwatch:GetMetricStatistics",
           "cloudwatch:ListMetrics"
         ],
         "Resource": "*"
       }
     ]
   }
   ```

## Slack alerts

Add to `backend/.env`:
```
SLACK_WEBHOOK_URL=https://hooks.slack.com/services/XXX/YYY/ZZZ
```

Then call:
```
curl -X POST http://localhost:8080/api/v1/alerts/test
```

## Next steps you should do

1. `go mod tidy` and `npm install`
2. Run both servers and open the dashboard
3. Create a real IAM user/role with the policy above
4. Turn on Cost Explorer in the AWS Console (it can take 24h for data)
5. Set `ENABLE_REAL_AWS=true` and test
6. Add Terraform later for the infrastructure itself

## API surface (MVP)

| Endpoint | Description |
|----------|-------------|
| GET /api/v1/dashboard | Combined payload for the main screen |
| GET /api/v1/costs/summary | Current + projected spend |
| GET /api/v1/costs/breakdown | Service breakdown |
| GET /api/v1/anomalies | Cost spikes |
| GET /api/v1/waste | Idle EC2, unattached EBS, unused EIPs, etc. |
| GET /api/v1/recommendations | Fix suggestions + CLI / Terraform snippets |
| POST /api/v1/alerts/test | Send a test Slack message |
