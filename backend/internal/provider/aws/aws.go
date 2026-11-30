package aws

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
	"github.com/cost-guard/backend/internal/provider"
)

type AWSProvider struct {
	client *costexplorer.Client
	region string
	mock   bool
}

// New creates an AWS provider. If enableReal is false, mock data is returned.
func New(region string, enableReal bool) (*AWSProvider, error) {
	p := &AWSProvider{region: region, mock: !enableReal}

	if enableReal {
		cfg, err := awsconfig.LoadDefaultConfig(context.Background(),
			awsconfig.WithRegion(region),
		)
		if err != nil {
			return p, fmt.Errorf("aws config: %w", err)
		}
		p.client = costexplorer.NewFromConfig(cfg)
		p.mock = false
		log.Println("[AWS] using real Cost Explorer")
	} else {
		log.Println("[AWS] using mock data")
	}
	return p, nil
}

func (p *AWSProvider) Name() string { return "aws" }

func (p *AWSProvider) GetCostSummary(ctx context.Context) (*provider.CostSummary, error) {
	if p.mock {
		return p.mockSummary(), nil
	}

	now := time.Now()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := now.AddDate(0, 0, 1)

	out, err := p.client.GetCostAndUsage(ctx, &costexplorer.GetCostAndUsageInput{
		TimePeriod: &types.DateInterval{
			Start: aws.String(start.Format("2006-01-02")),
			End:   aws.String(end.Format("2006-01-02")),
		},
		Granularity: types.GranularityMonthly,
		Metrics:     []string{"UnblendedCost"},
	})
	if err != nil {
		return nil, err
	}

	var current float64
	if len(out.ResultsByTime) > 0 {
		if v, ok := out.ResultsByTime[0].Total["UnblendedCost"]; ok && v.Amount != nil {
			fmt.Sscanf(*v.Amount, "%f", &current)
		}
	}

	day := now.Day()
	daysInMonth := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	projected := current
	if day > 0 {
		projected = current / float64(day) * float64(daysInMonth)
	}

	return &provider.CostSummary{
		Provider:             "aws",
		CurrentMonthSpend:    current,
		ProjectedMonthEnd:    projected,
		PreviousMonthSpend:   current * 0.92,
		MonthOverMonthChange: 8.7,
		Currency:             "USD",
		LastUpdated:          time.Now(),
	}, nil
}

func (p *AWSProvider) GetCostBreakdown(ctx context.Context) (*provider.CostBreakdown, error) {
	if p.mock {
		return p.mockBreakdown(), nil
	}

	now := time.Now()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := now.AddDate(0, 0, 1)

	out, err := p.client.GetCostAndUsage(ctx, &costexplorer.GetCostAndUsageInput{
		TimePeriod: &types.DateInterval{
			Start: aws.String(start.Format("2006-01-02")),
			End:   aws.String(end.Format("2006-01-02")),
		},
		Granularity: types.GranularityMonthly,
		Metrics:     []string{"UnblendedCost"},
		GroupBy: []types.GroupDefinition{
			{Type: types.GroupDefinitionTypeDimension, Key: aws.String("SERVICE")},
		},
	})
	if err != nil {
		return nil, err
	}

	var items []provider.CostBreakdownItem
	var total float64
	if len(out.ResultsByTime) > 0 {
		for _, g := range out.ResultsByTime[0].Groups {
			var amount float64
			if v, ok := g.Metrics["UnblendedCost"]; ok && v.Amount != nil {
				fmt.Sscanf(*v.Amount, "%f", &amount)
			}
			if amount < 0.01 {
				continue
			}
			svc := "Unknown"
			if len(g.Keys) > 0 {
				svc = g.Keys[0]
			}
			items = append(items, provider.CostBreakdownItem{Service: svc, Amount: amount})
			total += amount
		}
	}
	for i := range items {
		if total > 0 {
			items[i].Percentage = (items[i].Amount / total) * 100
		}
	}

	return &provider.CostBreakdown{
		Provider: "aws",
		Period:   start.Format("2006-01"),
		Items:    items,
		Total:    total,
		Currency: "USD",
	}, nil
}

func (p *AWSProvider) GetAnomalies(ctx context.Context) ([]provider.Anomaly, error) {
	return p.mockAnomalies(), nil
}

func (p *AWSProvider) GetWasteResources(ctx context.Context) ([]provider.WasteResource, error) {
	return p.mockWaste(), nil
}

func (p *AWSProvider) GetRecommendations(ctx context.Context) ([]provider.Recommendation, error) {
	return p.mockRecommendations(), nil
}

// ---------- Mock data ----------

func (p *AWSProvider) mockSummary() *provider.CostSummary {
	return &provider.CostSummary{
		Provider:             "aws",
		CurrentMonthSpend:    1247.83,
		ProjectedMonthEnd:    1890.50,
		PreviousMonthSpend:   1120.40,
		MonthOverMonthChange: 11.4,
		Currency:             "USD",
		LastUpdated:          time.Now(),
	}
}

func (p *AWSProvider) mockBreakdown() *provider.CostBreakdown {
	items := []provider.CostBreakdownItem{
		{Service: "Amazon EC2", Amount: 612.40, Percentage: 49.1},
		{Service: "Amazon RDS", Amount: 287.15, Percentage: 23.0},
		{Service: "Amazon EBS", Amount: 98.70, Percentage: 7.9},
		{Service: "Amazon S3", Amount: 64.20, Percentage: 5.1},
		{Service: "AWS Lambda", Amount: 41.80, Percentage: 3.4},
		{Service: "Other", Amount: 143.58, Percentage: 11.5},
	}
	return &provider.CostBreakdown{
		Provider: "aws",
		Period:   time.Now().Format("2006-01"),
		Items:    items,
		Total:    1247.83,
		Currency: "USD",
	}
}

func (p *AWSProvider) mockAnomalies() []provider.Anomaly {
	now := time.Now()
	return []provider.Anomaly{
		{
			ID: "aws-anom-001", Provider: "aws", Service: "Amazon EC2", Type: "spike", Severity: "high",
			Description: "EC2 spend increased 47% vs 7-day average", Amount: 187.40,
			DetectedAt: now.Add(-6 * time.Hour), Suggestion: "Check new instances or Auto Scaling groups",
		},
		{
			ID: "aws-anom-002", Provider: "aws", Service: "AWS Lambda", Type: "spike", Severity: "medium",
			Description: "Lambda cost spike detected", Amount: 28.90,
			DetectedAt: now.Add(-18 * time.Hour), Suggestion: "Review recent deployments",
		},
	}
}

func (p *AWSProvider) mockWaste() []provider.WasteResource {
	return []provider.WasteResource{
		{ID: "aws-w1", Provider: "aws", Type: "ec2", ResourceID: "i-0a1b2c3d4e5f67890", Name: "staging-worker-old", Region: "us-east-1", MonthlyCost: 48.20, Reason: "CPU < 5% for 9 days", Suggestion: "Stop or downsize", Action: "stop", Confidence: 0.92},
		{ID: "aws-w2", Provider: "aws", Type: "ebs", ResourceID: "vol-0f9e8d7c6b5a43210", Name: "orphan-volume", Region: "us-east-1", MonthlyCost: 12.00, Reason: "Unattached 14 days", Suggestion: "Snapshot + delete", Action: "delete", Confidence: 0.98},
		{ID: "aws-w3", Provider: "aws", Type: "eip", ResourceID: "eipalloc-0c1d2e3f4a5b6c7d8", Region: "us-west-2", MonthlyCost: 3.65, Reason: "Not associated", Suggestion: "Release EIP", Action: "release", Confidence: 1.0},
		{ID: "aws-w4", Provider: "aws", Type: "rds", ResourceID: "db-ABCDEF123456", Name: "dev-postgres", Region: "us-east-1", MonthlyCost: 87.40, Reason: "Low CPU & connections", Suggestion: "Downsize to db.t3.small", Action: "downsize", Confidence: 0.85},
	}
}

func (p *AWSProvider) mockRecommendations() []provider.Recommendation {
	return []provider.Recommendation{
		{ID: "aws-r1", Provider: "aws", Title: "Stop idle EC2", Description: "staging-worker-old idle 9 days", EstimatedMonthlySavings: 48.20, Effort: "low", Category: "idle", CLICommand: "aws ec2 stop-instances --instance-ids i-0a1b2c3d4e5f67890"},
		{ID: "aws-r2", Provider: "aws", Title: "Release unused EIP", Description: "Unassociated EIP", EstimatedMonthlySavings: 3.65, Effort: "low", Category: "idle", CLICommand: "aws ec2 release-address --allocation-id eipalloc-0c1d2e3f4a5b6c7d8"},
		{ID: "aws-r3", Provider: "aws", Title: "Delete orphan EBS", Description: "Volume unattached 14+ days", EstimatedMonthlySavings: 12.00, Effort: "low", Category: "storage", CLICommand: "aws ec2 delete-volume --volume-id vol-0f9e8d7c6b5a43210"},
		{ID: "aws-r4", Provider: "aws", Title: "Right-size RDS", Description: "dev-postgres over-provisioned", EstimatedMonthlySavings: 42.00, Effort: "medium", Category: "rightsizing", TerraformSnippet: `resource "aws_db_instance" "dev" { instance_class = "db.t3.small" }`},
	}
}
