package azure

import (
	"context"
	"log"
	"time"

	"github.com/cost-guard/backend/internal/provider"
)

type AzureProvider struct {
	subscriptionID string
	mock           bool
}

func New(subscriptionID string, enableReal bool) (*AzureProvider, error) {
	p := &AzureProvider{subscriptionID: subscriptionID, mock: !enableReal}
	if enableReal {
		log.Println("[Azure] real mode requested (Cost Management API not wired yet) → falling back to mock")
		p.mock = true
	} else {
		log.Println("[Azure] using mock data")
	}
	return p, nil
}

func (p *AzureProvider) Name() string { return "azure" }

func (p *AzureProvider) GetCostSummary(ctx context.Context) (*provider.CostSummary, error) {
	return &provider.CostSummary{
		Provider:             "azure",
		CurrentMonthSpend:    842.50,
		ProjectedMonthEnd:    1210.00,
		PreviousMonthSpend:   790.20,
		MonthOverMonthChange: 6.6,
		Currency:             "USD",
		LastUpdated:          time.Now(),
	}, nil
}

func (p *AzureProvider) GetCostBreakdown(ctx context.Context) (*provider.CostBreakdown, error) {
	items := []provider.CostBreakdownItem{
		{Service: "Virtual Machines", Amount: 380.00, Percentage: 45.1},
		{Service: "Azure SQL Database", Amount: 195.00, Percentage: 23.1},
		{Service: "Storage Accounts", Amount: 88.40, Percentage: 10.5},
		{Service: "App Service", Amount: 72.10, Percentage: 8.6},
		{Service: "Azure Functions", Amount: 31.20, Percentage: 3.7},
		{Service: "Other", Amount: 75.80, Percentage: 9.0},
	}
	return &provider.CostBreakdown{
		Provider: "azure",
		Period:   time.Now().Format("2006-01"),
		Items:    items,
		Total:    842.50,
		Currency: "USD",
	}, nil
}

func (p *AzureProvider) GetAnomalies(ctx context.Context) ([]provider.Anomaly, error) {
	now := time.Now()
	return []provider.Anomaly{
		{
			ID: "az-anom-001", Provider: "azure", Service: "Virtual Machines", Type: "spike", Severity: "medium",
			Description: "VM spend up 32% vs last week", Amount: 95.00,
			DetectedAt: now.Add(-10 * time.Hour), Suggestion: "Check for new VM scale sets or unexpected traffic",
		},
	}, nil
}

func (p *AzureProvider) GetWasteResources(ctx context.Context) ([]provider.WasteResource, error) {
	return []provider.WasteResource{
		{ID: "az-w1", Provider: "azure", Type: "vm", ResourceID: "/subscriptions/.../vm-dev-old", Name: "vm-dev-old", Region: "eastus", MonthlyCost: 55.00, Reason: "CPU < 3% for 12 days", Suggestion: "Deallocate or resize to B-series", Action: "stop", Confidence: 0.90},
		{ID: "az-w2", Provider: "azure", Type: "disk", ResourceID: "/subscriptions/.../disk-unattached-01", Name: "disk-unattached-01", Region: "eastus", MonthlyCost: 18.50, Reason: "Unattached managed disk 20 days", Suggestion: "Create snapshot then delete", Action: "delete", Confidence: 0.97},
		{ID: "az-w3", Provider: "azure", Type: "ip", ResourceID: "/subscriptions/.../pip-unused", Name: "pip-unused", Region: "westeurope", MonthlyCost: 3.65, Reason: "Public IP not associated", Suggestion: "Delete public IP", Action: "release", Confidence: 1.0},
	}, nil
}

func (p *AzureProvider) GetRecommendations(ctx context.Context) ([]provider.Recommendation, error) {
	return []provider.Recommendation{
		{ID: "az-r1", Provider: "azure", Title: "Deallocate idle VM", Description: "vm-dev-old idle 12 days", EstimatedMonthlySavings: 55.00, Effort: "low", Category: "idle", CLICommand: "az vm deallocate --ids /subscriptions/.../vm-dev-old"},
		{ID: "az-r2", Provider: "azure", Title: "Delete unattached disk", Description: "Managed disk not attached", EstimatedMonthlySavings: 18.50, Effort: "low", Category: "storage", CLICommand: "az disk delete --ids /subscriptions/.../disk-unattached-01 --yes"},
		{ID: "az-r3", Provider: "azure", Title: "Remove unused Public IP", Description: "Public IP not linked to any resource", EstimatedMonthlySavings: 3.65, Effort: "low", Category: "idle", CLICommand: "az network public-ip delete --ids /subscriptions/.../pip-unused"},
	}, nil
}
