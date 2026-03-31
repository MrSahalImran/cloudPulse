package simulator

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"

	alertService "github.com/MrSahalImran/cloudpulse/internal/services/alert"
)

// Scenario represents a realistic failure pattern that happens in real infrastructure.
// Each scenario has a name, the service it affects, what kind of alert it fires,
// and what the raw payload looks like (mimicking what AWS or GCP actually sends).
type Scenario struct {
	Name        string
	ServiceName string
	Source      string
	AlertType   string
	Severity    string
	Region      string
	// PayloadFn generates a realistic payload — we use a function so each alert
	// can have slightly different values (different CPU %, different error messages)
	PayloadFn func() map[string]interface{}
}

// Simulator fires realistic alerts at random intervals.
// It uses the same IngestAlert service method that real ingestors use —
// so if you swap it out for real AWS credentials, nothing else changes.
type Simulator struct {
	svc       *alertService.Service
	orgID     uuid.UUID
	scenarios []Scenario
}

func New(svc *alertService.Service, orgID uuid.UUID) *Simulator {
	return &Simulator{
		svc:       svc,
		orgID:     orgID,
		scenarios: buildScenarios(),
	}
}

// Run starts the simulator in a goroutine.
// It fires a random alert every 15-45 seconds.
// ctx is a context — when the server shuts down, ctx is cancelled and the loop stops cleanly.
func (s *Simulator) Run(ctx context.Context) {
	fmt.Println("Simulator started — firing realistic alerts...")

	// Seed some initial alerts immediately so the dashboard isn't empty on first load
	s.fireRandomAlert()
	s.fireRandomAlert()
	s.fireRandomAlert()

	// Then fire alerts at random intervals
	for {
		// time.After creates a channel that receives after the duration.
		// select blocks until one of the cases is ready.
		waitDuration := time.Duration(15+rand.Intn(30)) * time.Second
		select {
		case <-time.After(waitDuration):
			s.fireRandomAlert()
		case <-ctx.Done():
			// Context was cancelled (server shutting down) — exit cleanly
			fmt.Println("Simulator stopped")
			return
		}
	}
}

// fireRandomAlert picks a random scenario and ingests it.
func (s *Simulator) fireRandomAlert() {
	// rand.Intn(n) returns a random int between 0 and n-1
	scenario := s.scenarios[rand.Intn(len(s.scenarios))]

	input := alertService.IngestAlertInput{
		ServiceName:   scenario.ServiceName,
		Source:        scenario.Source,
		SourceAlertID: fmt.Sprintf("sim-%s-%d", scenario.ServiceName, time.Now().UnixNano()),
		AlertType:     scenario.AlertType,
		Severity:      scenario.Severity,
		Region:        scenario.Region,
		Payload:       scenario.PayloadFn(),
	}

	alert, err := s.svc.IngestAlert(s.orgID, input)
	if err != nil {
		fmt.Printf("Simulator error: %v\n", err)
		return
	}

	fmt.Printf("Simulator fired: [%s] %s on %s\n", alert.Severity, alert.AlertType, scenario.ServiceName)
}

// buildScenarios returns a realistic set of failure patterns.
// These mirror real incidents that SRE teams deal with every day.
func buildScenarios() []Scenario {
	return []Scenario{
		{
			Name:        "Auth service high CPU",
			ServiceName: "auth-service",
			Source:      "aws_cloudwatch",
			AlertType:   "HighCPUUtilization",
			Severity:    "high",
			Region:      "us-east-1",
			PayloadFn: func() map[string]interface{} {
				return map[string]interface{}{
					"metric":     "CPUUtilization",
					"value":      80 + rand.Intn(18),
					"threshold":  80,
					"unit":       "Percent",
					"dimensions": map[string]string{"InstanceId": "i-0abc123"},
					"alarm_arn":  "arn:aws:cloudwatch:us-east-1:123456789:alarm:auth-cpu-high",
				}
			},
		},
		{
			Name:        "Payments API timeout spike",
			ServiceName: "payments-api",
			Source:      "aws_cloudwatch",
			AlertType:   "HighLatency",
			Severity:    "critical",
			Region:      "us-east-1",
			PayloadFn: func() map[string]interface{} {
				return map[string]interface{}{
					"metric":        "TargetResponseTime",
					"value":         float64(2000 + rand.Intn(3000)),
					"threshold":     1000,
					"unit":          "Milliseconds",
					"load_balancer": "app/payments-alb/abc123",
				}
			},
		},
		{
			Name:        "User service OOM",
			ServiceName: "user-service",
			Source:      "gcp_monitoring",
			AlertType:   "OOMKilled",
			Severity:    "critical",
			Region:      "us-central1",
			PayloadFn: func() map[string]interface{} {
				return map[string]interface{}{
					"metric":    "container/memory/used_bytes",
					"value":     2147483648,
					"threshold": 2147483648,
					"container": "user-service",
					"namespace": "production",
					"reason":    "OOMKilled",
				}
			},
		},
		{
			Name:        "Database connection pool exhausted",
			ServiceName: "postgres-primary",
			Source:      "aws_cloudwatch",
			AlertType:   "DatabaseConnectionsHigh",
			Severity:    "high",
			Region:      "us-east-1",
			PayloadFn: func() map[string]interface{} {
				return map[string]interface{}{
					"metric":      "DatabaseConnections",
					"value":       480 + rand.Intn(20),
					"threshold":   480,
					"db_instance": "cloudpulse-prod",
					"engine":      "postgres",
				}
			},
		},
		{
			Name:        "Notification service disk full",
			ServiceName: "notification-service",
			Source:      "gcp_monitoring",
			AlertType:   "DiskUsageHigh",
			Severity:    "medium",
			Region:      "europe-west1",
			PayloadFn: func() map[string]interface{} {
				return map[string]interface{}{
					"metric":    "disk/bytes_used",
					"value":     90 + rand.Intn(8),
					"threshold": 90,
					"unit":      "Percent",
					"disk":      "/dev/sda1",
				}
			},
		},
		{
			Name:        "API gateway 5xx spike",
			ServiceName: "api-gateway",
			Source:      "aws_cloudwatch",
			AlertType:   "High5xxErrorRate",
			Severity:    "critical",
			Region:      "us-west-2",
			PayloadFn: func() map[string]interface{} {
				return map[string]interface{}{
					"metric":    "5XXError",
					"value":     15 + rand.Intn(20),
					"threshold": 5,
					"unit":      "Percent",
					"api_name":  "cloudpulse-api",
					"stage":     "production",
				}
			},
		},
	}
}
