package models

import "time"

type CostSummary struct {
	CurrentMonthSpend   float64 `json:"current_month_spend"`
	ProjectedMonthEnd   float64 `json:"projected_month_end"`
	PreviousMonthSpend  float64 `json:"previous_month_spend"`
	MonthOverMonthChange float64 `json:"month_over_month_change_pct"`
	Currency            string  `json:"currency"`
	LastUpdated         time.Time `json:"last_updated"`
}

type CostBreakdownItem struct {
	Service     string  `json:"service"`
	Amount      float64 `json:"amount"`
	Percentage  float64 `json:"percentage"`
	ChangePct   float64 `json:"change_pct,omitempty"`
}

type CostBreakdown struct {
	Period    string               `json:"period"`
	Items     []CostBreakdownItem  `json:"items"`
	Total     float64              `json:"total"`
	Currency  string               `json:"currency"`
}

type Anomaly struct {
	ID          string    `json:"id"`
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
	ID           string  `json:"id"`
	Type         string  `json:"type"` // ec2, ebs, eip, rds, etc
	ResourceID   string  `json:"resource_id"`
	Name         string  `json:"name,omitempty"`
	Region       string  `json:"region"`
	MonthlyCost  float64 `json:"monthly_cost"`
	Reason       string  `json:"reason"`
	Suggestion   string  `json:"suggestion"`
	Action       string  `json:"action"` // stop, delete, downsize, release
	Confidence   float64 `json:"confidence"`
}

type Recommendation struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Savings     float64 `json:"estimated_monthly_savings"`
	Effort      string  `json:"effort"` // low, medium, high
	Category    string  `json:"category"`
	TerraformSnippet string `json:"terraform_snippet,omitempty"`
	CLICommand  string  `json:"cli_command,omitempty"`
}

type DashboardResponse struct {
	Summary         CostSummary      `json:"summary"`
	TopWaste        []WasteResource  `json:"top_waste"`
	RecentAnomalies []Anomaly        `json:"recent_anomalies"`
	TopServices     []CostBreakdownItem `json:"top_services"`
}
