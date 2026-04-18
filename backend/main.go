package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strings"
)

type Issue struct {
	ID          string `json:"id"`
	Issue       string `json:"issue"`
	Severity    string `json:"severity"`
	Cloud       string `json:"cloud"`
	Resource    string `json:"resource"`
	Region      string `json:"region"`
	Status      string `json:"status"`
	RiskScore   int    `json:"riskScore"`
}

// Exact data from your screenshot
var issues = []Issue{
	{"1", "S3 Bucket Publicly Accessible", "High", "AWS", "customer-data-prod", "us-east-1", "Open", 95},
	{"2", "MFA Not Enabled on Admin Account", "High", "AWS", "admin-user-group", "global", "Resolved", 92},
	{"3", "VM Instance Without Encryption", "High", "Azure", "webapp-vm-01", "eastus", "Open", 89},
	{"4", "IAM Role Overprivileged", "High", "AWS", "lambda-execution-role", "us-west-2", "Open", 87},
	{"5", "Firewall Rule Too Permissive", "High", "GCP", "production-vpc", "us-central1", "Open", 84},
	{"6", "SSL Certificate Expired", "Medium", "Azure", "api-gateway-cert", "westus2", "Open", 72},
	{"7", "Database Backup Missing", "Medium", "AWS", "analytics-rds", "eu-west-1", "Open", 68},
	{"8", "Cloud Storage Access Logging Disabled", "Medium", "GCP", "app-data-bucket", "europe-west1", "Open", 64},
	{"9", "Network Security Group Too Open", "Low", "Azure", "dev-nsg", "northeurope", "Open", 45},
	{"10", "CloudWatch Logging Disabled", "Low", "AWS", "lambda-function-dev", "ap-southeast-1", "Open", 38},
}

// Handler
func getIssues(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	query := r.URL.Query()
	severity := strings.ToLower(query.Get("severity"))
	cloud := strings.ToLower(query.Get("cloud"))
	status := strings.ToLower(query.Get("status"))

	var filtered []Issue

	for _, issue := range issues {
		if severity != "" && strings.ToLower(issue.Severity) != severity {
			continue
		}
		if cloud != "" && strings.ToLower(issue.Cloud) != cloud {
			continue
		}
		if status != "" && strings.ToLower(issue.Status) != status {
			continue
		}
		filtered = append(filtered, issue)
	}

	// Sort by Risk Score (descending)
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].RiskScore > filtered[j].RiskScore
	})

	json.NewEncoder(w).Encode(filtered)
}

// Summary stats (for sidebar)
func getStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	total := len(issues)
	highRisk := 0
	totalScore := 0

	for _, issue := range issues {
		totalScore += issue.RiskScore
		if issue.RiskScore >= 80 {
			highRisk++
		}
	}

	avg := totalScore / total

	stats := map[string]int{
		"totalIssues": total,
		"highRisk":    highRisk,
		"avgRisk":     avg,
	}

	json.NewEncoder(w).Encode(stats)
}

func main() {
	http.HandleFunc("/issues", getIssues)
	http.HandleFunc("/stats", getStats)

	log.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}