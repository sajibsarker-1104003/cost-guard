package services

import (
	"context"
	"log"
	"sort"

	"github.com/cost-guard/backend/internal/config"
	"github.com/cost-guard/backend/internal/provider"
	awsprovider "github.com/cost-guard/backend/internal/provider/aws"
	azureprovider "github.com/cost-guard/backend/internal/provider/azure"
	gcpprovider "github.com/cost-guard/backend/internal/provider/gcp"
)

// CostService aggregates data from one or more cloud providers.
type CostService struct {
	providers []provider.CloudProvider
}

func NewCostService(cfg *config.Config) (*CostService, error) {
	s := &CostService{}

	// AWS – always available
	awsProv, err := awsprovider.New(cfg.AWSRegion, cfg.EnableRealAWS)
	if err != nil {
		log.Printf("AWS provider warning: %v", err)
	}
	s.providers = append(s.providers, awsProv)

	// Azure
	if cfg.EnableAzure {
		az, err := azureprovider.New(cfg.AzureSubscription, false) // real not wired yet
		if err != nil {
			log.Printf("Azure provider warning: %v", err)
		} else {
			s.providers = append(s.providers, az)
		}
	}

	// GCP
	if cfg.EnableGCP {
		g, err := gcpprovider.New(cfg.GCPProjectID, false) // real not wired yet
		if err != nil {
			log.Printf("GCP provider warning: %v", err)
		} else {
			s.providers = append(s.providers, g)
		}
	}

	log.Printf("CostService ready with %d provider(s):", len(s.providers))
	for _, p := range s.providers {
		log.Printf("  → %s", p.Name())
	}
	return s, nil
}

func (s *CostService) GetDashboard(ctx context.Context) (*provider.DashboardResponse, error) {
	var summaries []provider.CostSummary
	var allWaste []provider.WasteResource
	var allAnomalies []provider.Anomaly
	var allServices []provider.CostBreakdownItem
	var totalSpend, totalProjected float64

	for _, p := range s.providers {
		sum, err := p.GetCostSummary(ctx)
		if err != nil {
			log.Printf("[%s] summary error: %v", p.Name(), err)
			continue
		}
		summaries = append(summaries, *sum)
		totalSpend += sum.CurrentMonthSpend
		totalProjected += sum.ProjectedMonthEnd

		waste, _ := p.GetWasteResources(ctx)
		allWaste = append(allWaste, waste...)

		anoms, _ := p.GetAnomalies(ctx)
		allAnomalies = append(allAnomalies, anoms...)

		bd, _ := p.GetCostBreakdown(ctx)
		if bd != nil {
			allServices = append(allServices, bd.Items...)
		}
	}

	sort.Slice(allWaste, func(i, j int) bool {
		return allWaste[i].MonthlyCost > allWaste[j].MonthlyCost
	})
	if len(allWaste) > 12 {
		allWaste = allWaste[:12]
	}

	sort.Slice(allServices, func(i, j int) bool {
		return allServices[i].Amount > allServices[j].Amount
	})
	if len(allServices) > 10 {
		allServices = allServices[:10]
	}

	return &provider.DashboardResponse{
		Summaries:       summaries,
		TotalSpend:      totalSpend,
		TotalProjected:  totalProjected,
		TopWaste:        allWaste,
		RecentAnomalies: allAnomalies,
		TopServices:     allServices,
	}, nil
}

func (s *CostService) GetCostSummary(ctx context.Context) ([]provider.CostSummary, error) {
	var out []provider.CostSummary
	for _, p := range s.providers {
		sum, err := p.GetCostSummary(ctx)
		if err != nil {
			continue
		}
		out = append(out, *sum)
	}
	return out, nil
}

func (s *CostService) GetCostBreakdown(ctx context.Context) ([]provider.CostBreakdown, error) {
	var out []provider.CostBreakdown
	for _, p := range s.providers {
		bd, err := p.GetCostBreakdown(ctx)
		if err != nil {
			continue
		}
		out = append(out, *bd)
	}
	return out, nil
}

func (s *CostService) GetAnomalies(ctx context.Context) ([]provider.Anomaly, error) {
	var out []provider.Anomaly
	for _, p := range s.providers {
		list, err := p.GetAnomalies(ctx)
		if err != nil {
			continue
		}
		out = append(out, list...)
	}
	return out, nil
}

func (s *CostService) GetWasteResources(ctx context.Context) ([]provider.WasteResource, error) {
	var out []provider.WasteResource
	for _, p := range s.providers {
		list, err := p.GetWasteResources(ctx)
		if err != nil {
			continue
		}
		out = append(out, list...)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].MonthlyCost > out[j].MonthlyCost })
	return out, nil
}

func (s *CostService) GetRecommendations(ctx context.Context) ([]provider.Recommendation, error) {
	var out []provider.Recommendation
	for _, p := range s.providers {
		list, err := p.GetRecommendations(ctx)
		if err != nil {
			continue
		}
		out = append(out, list...)
	}
	return out, nil
}
