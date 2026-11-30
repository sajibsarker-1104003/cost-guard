package handlers

import (
	"net/http"

	"github.com/cost-guard/backend/internal/services"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	cost  *services.CostService
	alert *services.AlertService
}

func NewHandler(cost *services.CostService, alert *services.AlertService) *Handler {
	return &Handler{cost: cost, alert: alert}
}

// GetDashboard godoc
// @Summary      Get full dashboard data
// @Description  Aggregated data from all enabled cloud providers
// @Tags         Dashboard
// @Produce      json
// @Success      200  {object}  provider.DashboardResponse
// @Failure      500  {object}  map[string]string
// @Router       /dashboard [get]
func (h *Handler) GetDashboard(c *gin.Context) {
	data, err := h.cost.GetDashboard(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

// GetCostSummary godoc
// @Summary      Get cost summary (all providers)
// @Tags         Costs
// @Produce      json
// @Success      200  {array}  provider.CostSummary
// @Router       /costs/summary [get]
func (h *Handler) GetCostSummary(c *gin.Context) {
	data, err := h.cost.GetCostSummary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

// GetCostBreakdown godoc
// @Summary      Get cost breakdown by service (all providers)
// @Tags         Costs
// @Produce      json
// @Success      200  {array}  provider.CostBreakdown
// @Router       /costs/breakdown [get]
func (h *Handler) GetCostBreakdown(c *gin.Context) {
	data, err := h.cost.GetCostBreakdown(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

// GetAnomalies godoc
// @Summary      Get cost anomalies (all providers)
// @Tags         Anomalies
// @Produce      json
// @Success      200  {array}  provider.Anomaly
// @Router       /anomalies [get]
func (h *Handler) GetAnomalies(c *gin.Context) {
	data, err := h.cost.GetAnomalies(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

// GetWasteResources godoc
// @Summary      Get waste / idle resources (all providers)
// @Tags         Waste
// @Produce      json
// @Success      200  {array}  provider.WasteResource
// @Router       /waste [get]
func (h *Handler) GetWasteResources(c *gin.Context) {
	data, err := h.cost.GetWasteResources(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

// GetRecommendations godoc
// @Summary      Get optimization recommendations (all providers)
// @Tags         Recommendations
// @Produce      json
// @Success      200  {array}  provider.Recommendation
// @Router       /recommendations [get]
func (h *Handler) GetRecommendations(c *gin.Context) {
	data, err := h.cost.GetRecommendations(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

// TestAlert godoc
// @Summary      Send test Slack alert
// @Tags         Alerts
// @Produce      json
// @Success      200  {object}  map[string]string
// @Failure      400  {object}  map[string]string
// @Router       /alerts/test [post]
func (h *Handler) TestAlert(c *gin.Context) {
	if err := h.alert.TestAlert(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Test alert sent successfully"})
}
