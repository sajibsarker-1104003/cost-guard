package provider

import (
	"context"
	"time"
)

// CloudProvider is the common interface every cloud must implement.
type CloudProvider interface {
	// Name returns the provider name: "aws", "azure", "gcp"
	Name() string

	// GetCostSummary returns current + projected spend
	GetCostSummary(ctx context.Context) (*CostSummary, error)

	// GetCostBreakdown returns cost grouped by service
	GetCostBreakdown(ctx context.Context) (*CostBreakdown, error)

	// GetAnomalies returns detected cost anomalies
	GetAnomalies(ctx context.Context) ([]Anomaly, error)

	// GetWasteResources returns idle / waste resources
	GetWasteResources(ctx context.Context) ([]WasteResource, error)

	// GetRecommendations returns actionable optimization suggestions
	GetRecommendations(ctx context.Context) ([]Recommendation, error)
}

// ---------- Unified models (same for every cloud) ----------

type CostSummary struct {
	Provider             string    `json:"provider"` // aws | azure | gcp
	CurrentMonthSpend    float64   `json:"current_month_spend"`
	ProjectedMonthEnd    float64   `json:"projected_month_end"`
	PreviousMonthSpend   float64   `json:"previous_month_spend"`
	MonthOverMonthChange float64   `json:"month_over_month_change_pct"`
	Currency             string    `json:"currency"`
	LastUpdated          time.Time `json:"last_updated"`
}

type CostBreakdownItem struct {
	Service    string  `json:"service"`
	Amount     float64 `json:"amount"`
	Percentage float64 `json:"percentage"`
	ChangePct  float64 `json:"change_pct,omitempty"`
}

type CostBreakdown struct {
	Provider string              `json:"provider"`
	Period   string              `json:"period"`
	Items    []CostBreakdownItem `json:"items"`
	Total    float64             `json:"total"`
	Currency string              `json:"currency"`
}

type Anomaly struct {
	ID          string    `json:"id"`
	Provider    string    `json:"provider"`
	Service     string    `json:"service"`
	ResourceID  string    `json:"resource_id,omitempty"`
	Type        string    `json:"type"` // spike, idle, overprovisioned
	Severity    string    `json:"severity"` // low, medium, high
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
	DetectedAt  time.Time `json:"detected_at"`
	Suggestion  string    `json:"suggestion"`
}

type WasteResource struct {
	ID          string  `json:"id"`
	Provider    string  `json:"provider"`
	Type        string  `json:"type"` // ec2, ebs, eip, rds, vm, disk, ip, sql...
	ResourceID  string  `json:"resource_id"`
	Name        string  `json:"name,omitempty"`
	Region      string  `json:"region"`
	MonthlyCost float64 `json:"monthly_cost"`
	Reason      string  `json:"reason"`
	Suggestion  string  `json:"suggestion"`
	Action      string  `json:"action"` // stop, delete, downsize, release
	Confidence  float64 `json:"confidence"`
}

type Recommendation struct {
	ID                     string  `json:"id"`
	Provider               string  `json:"provider"`
	Title                  string  `json:"title"`
	Description            string  `json:"description"`
	EstimatedMonthlySavings float64 `json:"estimated_monthly_savings"`
	Effort                 string  `json:"effort"` // low, medium, high
	Category               string  `json:"category"`
	TerraformSnippet       string  `json:"terraform_snippet,omitempty"`
	CLICommand             string  `json:"cli_command,omitempty"`
}

// Dashboard aggregates data from one or more providers
type DashboardResponse struct {
	Summaries       []CostSummary       `json:"summaries"`        // one per provider
	TotalSpend      float64             `json:"total_spend"`
	TotalProjected  float64             `json:"total_projected"`
	TopWaste        []WasteResource     `json:"top_waste"`
	RecentAnomalies []Anomaly           `json:"recent_anomalies"`
	TopServices     []CostBreakdownItem `json:"top_services"`
}
