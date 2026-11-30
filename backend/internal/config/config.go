package config

import (
	"os"
	"strconv"
)

type Config struct {
	AWSRegion         string
	AWSProfile        string
	EnableRealAWS     bool
	EnableAzure       bool
	AzureSubscription string
	EnableGCP         bool
	GCPProjectID      string
	SlackWebhookURL   string
	EmailFrom         string
	AnomalyThreshold  float64
	IdleDaysThreshold int
}

func Load() *Config {
	threshold, _ := strconv.ParseFloat(getEnv("ANOMALY_THRESHOLD", "30"), 64)
	idleDays, _ := strconv.Atoi(getEnv("IDLE_DAYS_THRESHOLD", "7"))

	return &Config{
		AWSRegion:         getEnv("AWS_REGION", "us-east-1"),
		AWSProfile:        getEnv("AWS_PROFILE", ""),
		EnableRealAWS:     getEnv("ENABLE_REAL_AWS", "false") == "true",
		EnableAzure:       getEnv("ENABLE_AZURE", "true") == "true", // default on for demo
		AzureSubscription: getEnv("AZURE_SUBSCRIPTION_ID", ""),
		EnableGCP:         getEnv("ENABLE_GCP", "true") == "true", // default on for demo
		GCPProjectID:      getEnv("GCP_PROJECT_ID", ""),
		SlackWebhookURL:   getEnv("SLACK_WEBHOOK_URL", ""),
		EmailFrom:         getEnv("EMAIL_FROM", ""),
		AnomalyThreshold:  threshold,
		IdleDaysThreshold: idleDays,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
