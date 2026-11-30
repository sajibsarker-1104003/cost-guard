package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/cost-guard/backend/internal/config"
	"github.com/cost-guard/backend/internal/models"
)

type AlertService struct {
	cfg *config.Config
}

func NewAlertService(cfg *config.Config) *AlertService {
	return &AlertService{cfg: cfg}
}

type SlackMessage struct {
	Text        string       `json:"text,omitempty"`
	Blocks      []SlackBlock `json:"blocks,omitempty"`
	Attachments []any        `json:"attachments,omitempty"`
}

type SlackBlock struct {
	Type string      `json:"type"`
	Text *SlackText  `json:"text,omitempty"`
}

type SlackText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func (s *AlertService) SendWasteAlert(w models.WasteResource) error {
	if s.cfg.SlackWebhookURL == "" {
		return fmt.Errorf("SLACK_WEBHOOK_URL not configured")
	}

	msg := fmt.Sprintf(
		":money_with_wings: *Cost Guard Alert*\n\n"+
			"*Resource:* `%s` (%s)\n"+
			"*Reason:* %s\n"+
			"*Estimated monthly waste:* $%.2f\n"+
			"*Suggestion:* %s\n"+
			"*Action:* `%s`",
		w.ResourceID, w.Type, w.Reason, w.MonthlyCost, w.Suggestion, w.Action,
	)

	return s.postSlack(msg)
}

func (s *AlertService) SendAnomalyAlert(a models.Anomaly) error {
	if s.cfg.SlackWebhookURL == "" {
		return fmt.Errorf("SLACK_WEBHOOK_URL not configured")
	}

	msg := fmt.Sprintf(
		":warning: *Cost Anomaly Detected*\n\n"+
			"*Service:* %s\n"+
			"*Type:* %s | *Severity:* %s\n"+
			"*Description:* %s\n"+
			"*Amount:* $%.2f\n"+
			"*Suggestion:* %s",
		a.Service, a.Type, a.Severity, a.Description, a.Amount, a.Suggestion,
	)

	return s.postSlack(msg)
}

func (s *AlertService) TestAlert() error {
	if s.cfg.SlackWebhookURL == "" {
		return fmt.Errorf("SLACK_WEBHOOK_URL not configured — set it in .env")
	}

	msg := fmt.Sprintf(
		":white_check_mark: *Cost Guard test alert*\n"+
			"Sent at %s\n"+
			"If you see this, Slack integration is working.",
		time.Now().Format(time.RFC3339),
	)
	return s.postSlack(msg)
}

func (s *AlertService) postSlack(text string) error {
	payload := SlackMessage{Text: text}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(s.cfg.SlackWebhookURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("slack returned status %d", resp.StatusCode)
	}
	return nil
}
