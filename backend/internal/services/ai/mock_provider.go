package ai

import (
	"context"
	"fmt"
	"time"
)

// mock provider reutnr hadrcoded response instantly
// in developemtn without api key

type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (m *MockProvider) GenerateRCA(ctx context.Context, req RCARequest) (*RCAResponse, error) {
	// simulate a small delay so it feelslike a real apicall
	time.Sleep(500 * time.Millisecond)

	rootCause, fix := getRCAForAlert(req.AlertType, req.ServiceName, req.Region)

	return &RCAResponse{
		RootCause:      rootCause,
		RecommendedFix: fix,
		Confidence:     "high",
		TokensUsed:     0,
		ModelVersion:   "mock-v1",
	}, nil
}

func getRCAForAlert(alertType, serviceName, region string) (rootCause, fix string) {
	switch alertType {
	case "HighCPUUtilization":
		return fmt.Sprintf(
				"The %s service in %s is experiencing CPU saturation above 80%%. "+
					"This is likely caused by an increase in request volume, "+
					"an inefficient query or loop introduced in a recent deployment, "+
					"or a background job competing for CPU resources.",
				serviceName, region,
			),
			"1. Check recent deployments in the last 2 hours for any code changes.\n" +
				"2. Run `top` or check CloudWatch metrics for the specific process consuming CPU.\n" +
				"3. If caused by traffic spike, scale horizontally by adding instances.\n" +
				"4. If caused by a bad query, identify via slow query logs and optimize.\n" +
				"5. Consider adding CPU-based auto-scaling if not already configured."

	case "HighLatency":
		return fmt.Sprintf(
				"The %s service is showing elevated response times, "+
					"suggesting downstream dependency issues. "+
					"Common causes include database connection pool exhaustion, "+
					"a slow third-party API call, or network congestion between services in %s.",
				serviceName, region,
			),
			"1. Check database connection pool metrics — look for pool exhaustion.\n" +
				"2. Review distributed traces to identify the slowest span.\n" +
				"3. Check if any downstream services (%s dependencies) are also alerting.\n" +
				"4. Verify network latency between availability zones.\n" +
				"5. If database related, check for long-running queries and lock contention."

	case "OOMKilled":
		return fmt.Sprintf(
				"The %s container was killed by the OOM (Out of Memory) killer. "+
					"The process exceeded its memory limit. "+
					"This typically indicates a memory leak, "+
					"an unexpectedly large dataset being loaded into memory, "+
					"or insufficient memory limits set for the container.",
				serviceName,
			),
			"1. Immediately: restart the affected pod/container to restore service.\n" +
				"2. Check memory usage trend over the past 24 hours for gradual leak pattern.\n" +
				"3. Review heap dumps or memory profiles if available.\n" +
				"4. Check for recent changes to data processing batch sizes.\n" +
				"5. Increase memory limits as a short-term fix while investigating the root cause.\n" +
				"6. Set up memory-based alerting at 70% to catch this earlier next time."

	case "DatabaseConnectionsHigh":
		return fmt.Sprintf(
				"The database connection pool for %s is near or at capacity. "+
					"This prevents new connections from being established, "+
					"causing requests to queue and eventually timeout. "+
					"Common causes: connection leak in application code, "+
					"traffic spike without connection pooling, or long-running transactions.",
				serviceName,
			),
			"1. Check for connection leaks — connections opened but never closed in application code.\n" +
				"2. Verify PgBouncer or connection pooler is configured and healthy.\n" +
				"3. Identify long-running transactions with: SELECT * FROM pg_stat_activity WHERE state = 'active'.\n" +
				"4. Temporarily increase max_connections as emergency relief.\n" +
				"5. Review application code for missing connection.close() or defer patterns."

	case "DiskUsageHigh":
		return fmt.Sprintf(
				"Disk usage on %s has exceeded 90%%. "+
					"If the disk fills completely, the service will crash and data writes will fail. "+
					"Common causes: log files not being rotated, "+
					"database growth without archiving, or temp files accumulating.",
				serviceName,
			),
			"1. URGENT: Run `df -h` and `du -sh /*` to identify what's consuming space.\n" +
				"2. Check log files in /var/log — rotate or compress if large.\n" +
				"3. Clear old Docker images with `docker system prune`.\n" +
				"4. Check for core dumps in /tmp or /var/crash.\n" +
				"5. Set up log rotation (logrotate) to prevent recurrence.\n" +
				"6. Consider expanding the volume if growth is expected."

	case "High5xxErrorRate":
		return fmt.Sprintf(
				"The %s is returning 5xx errors at above the threshold rate. "+
					"This indicates server-side failures affecting users. "+
					"Likely causes: unhandled exceptions in recent deployment, "+
					"downstream service failure causing cascading errors, "+
					"or infrastructure issues in %s.",
				serviceName, region,
			),
			"1. Check application error logs immediately for stack traces.\n" +
				"2. Review recent deployments — consider rolling back if errors started post-deploy.\n" +
				"3. Check health of downstream dependencies (databases, caches, external APIs).\n" +
				"4. Verify infrastructure health in AWS/GCP console for the affected region.\n" +
				"5. Enable debug logging temporarily to capture detailed error context."

	default:
		return fmt.Sprintf(
				"An alert of type '%s' has been triggered on %s in %s. "+
					"The service is experiencing abnormal behavior that requires investigation. "+
					"Review the alert payload for specific metric values and thresholds.",
				alertType, serviceName, region,
			),
			"1. Review the alert payload for specific metric values.\n" +
				"2. Check service logs for errors around the time the alert fired.\n" +
				"3. Compare current metrics against baseline from the past 7 days.\n" +
				"4. Check for any recent deployments or configuration changes.\n" +
				"5. Escalate to the service owner if the root cause is not clear within 15 minutes."
	}
}
