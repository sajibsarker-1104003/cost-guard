package gcp

import (
	"context"
	"log"
	"time"

	"github.com/cost-guard/backend/internal/provider"
)

type GCPProvider struct {
	projectID string
	mock      bool
}

func New(projectID string, enableReal bool) (*GCPProvider, error) {
	p := &GCPProvider{projectID: projectID, mock: !enableReal}
	if enableReal {
		log.Println("[GCP] real mode requested (Cloud Billing API not wired yet) → falling back to mock")
		p.mock = true
	} else {
		log.Println("[GCP] using mock data")
	}
	return p, nil
}

func (p *GCPProvider) Name() string { return "gcp" }

func (p *GCPProvider) GetCostSummary(ctx context.Context) (*provider.CostSummary, error) {
	return &provider.CostSummary{
		Provider:             "gcp",
		CurrentMonthSpend:    615.30,
		ProjectedMonthEnd:    890.00,
		PreviousMonthSpend:   580.10,
		MonthOverMonthChange: 6.1,
		Currency:             "USD",
		LastUpdated:          time.Now(),
	}, nil
}

func (p *GCPProvider) GetCostBreakdown(ctx context.Context) (*provider.CostBreakdown, error) {
	items := []provider.CostBreakdownItem{
		{Service: "Compute Engine", Amount: 275.00, Percentage: 44.7},
		{Service: "Cloud SQL", Amount: 142.00, Percentage: 23.1},
		{Service: "Cloud Storage", Amount: 58.40, Percentage: 9.5},
		{Service: "Cloud Functions", Amount: 38.20, Percentage: 6.2},
		{Service: "Kubernetes Engine", Amount: 51.70, Percentage: 8.4},
		{Service: "Other", Amount: 50.00, Percentage: 8.1},
	}
	return &provider.CostBreakdown{
		Provider: "gcp",
		Period:   time.Now().Format("2006-01"),
		Items:    items,
		Total:    615.30,
		Currency: "USD",
	}, nil
}

func (p *GCPProvider) GetAnomalies(ctx context.Context) ([]provider.Anomaly, error) {
	now := time.Now()
	return []provider.Anomaly{
		{
			ID: "gcp-anom-001", Provider: "gcp", Service: "Compute Engine", Type: "spike", Severity: "high",
			Description: "GCE spend increased 41% vs 7-day average", Amount: 78.50,
			DetectedAt: now.Add(-4 * time.Hour), Suggestion: "Review new instance groups or sustained use discounts",
		},
	}, nil
}

func (p *GCPProvider) GetWasteResources(ctx context.Context) ([]provider.WasteResource, error) {
	return []provider.WasteResource{
		{ID: "gcp-w1", Provider: "gcp", Type: "gce", ResourceID: "projects/.../instances/dev-worker-1", Name: "dev-worker-1", Region: "us-central1", MonthlyCost: 42.00, Reason: "CPU < 4% for 8 days", Suggestion: "Stop or switch to e2-micro / preemptible", Action: "stop", Confidence: 0.91},
		{ID: "gcp-w2", Provider: "gcp", Type: "disk", ResourceID: "projects/.../disks/orphan-disk-01", Name: "orphan-disk-01", Region: "us-central1", MonthlyCost: 9.60, Reason: "Persistent disk not attached 15 days", Suggestion: "Snapshot + delete", Action: "delete", Confidence: 0.96},
		{ID: "gcp-w3", Provider: "gcp", Type: "ip", ResourceID: "projects/.../addresses/unused-ip", Name: "unused-ip", Region: "europe-west1", MonthlyCost: 2.92, Reason: "Static IP not in use", Suggestion: "Release static IP", Action: "release", Confidence: 1.0},
		{ID: "gcp-w4", Provider: "gcp", Type: "sql", ResourceID: "projects/.../instances/dev-postgres", Name: "dev-postgres", Region: "us-central1", MonthlyCost: 65.00, Reason: "Low CPU & connections on db-custom", Suggestion: "Downsize to db-f1-micro or stop off-hours", Action: "downsize", Confidence: 0.84},
	}, nil
}

func (p *GCPProvider) GetRecommendations(ctx context.Context) ([]provider.Recommendation, error) {
	return []provider.Recommendation{
		{ID: "gcp-r1", Provider: "gcp", Title: "Stop idle GCE instance", Description: "dev-worker-1 idle 8 days", EstimatedMonthlySavings: 42.00, Effort: "low", Category: "idle", CLICommand: "gcloud compute instances stop dev-worker-1 --zone=us-central1-a"},
		{ID: "gcp-r2", Provider: "gcp", Title: "Delete orphan persistent disk", Description: "Disk not attached 15+ days", EstimatedMonthlySavings: 9.60, Effort: "low", Category: "storage", CLICommand: "gcloud compute disks delete orphan-disk-01 --zone=us-central1-a"},
		{ID: "gcp-r3", Provider: "gcp", Title: "Release unused static IP", Description: "Static IP not associated", EstimatedMonthlySavings: 2.92, Effort: "low", Category: "idle", CLICommand: "gcloud compute addresses delete unused-ip --region=europe-west1"},
		{ID: "gcp-r4", Provider: "gcp", Title: "Right-size Cloud SQL", Description: "dev-postgres over-provisioned", EstimatedMonthlySavings: 30.00, Effort: "medium", Category: "rightsizing", CLICommand: "gcloud sql instances patch dev-postgres --tier=db-f1-micro"},
	}, nil
}
