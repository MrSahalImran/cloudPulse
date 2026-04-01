package correlation

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/MrSahalImran/cloudpulse/internal/models"
	"github.com/MrSahalImran/cloudpulse/internal/repository"
	"github.com/google/uuid"
)

const (
	windowSeconds = 300
)

// engine corelates incoming alerts into incidents
type Engine struct {
	incidentRepo *repository.IncidentRepository
	alertRepo    *repository.AlertRepository

	// alretchan is the chanel alerts are sent to for procssing
	// buferd at100 so the http handler never blocks wiating for corelation
	alertChan chan models.Alert
}

func NewEngine(incident *repository.IncidentRepository, alertRepo *repository.AlertRepository) *Engine {
	return &Engine{
		incidentRepo: incident,
		alertRepo:    alertRepo,
		alertChan:    make(chan models.Alert, 100),
	}
}

// ProcessAlert is called by http handler to send new alert for corelation for preocdssing
// called by alert service every time a new alert is igested
func (e *Engine) ProcessAlert(alert models.Alert) {
	select {
	case e.alertChan <- alert:
	default:
		// chanel full log and contineu without blocking http handler
		fmt.Printf("Correlation engine chanel full skipping alert %s\n", alert.ID)
	}
}

// run start the corelation engine loop
// gorouritne
func (e *Engine) Run(ctx context.Context) {
	fmt.Println("Correlation engine started")
	for {
		select {
		case alert := <-e.alertChan:
			if err := e.correlate(alert); err != nil {
				fmt.Printf("Correlation error for alert %s: %v\n", alert.ID, err)
			}
		case <-ctx.Done():
			fmt.Println("Correlation engine stopped")
			return
		}
	}
}

// for a givne alert it will decide does it bleong to and existing incident ror shoudl we create ane one
func (e *Engine) correlate(alert models.Alert) error {
	since := time.Now().Add(-windowSeconds * time.Second)

	existingIncident, err := e.incidentRepo.FindOpenIncidentForOrg(alert.OrgID, since)
	if err == nil && existingIncident != nil {
		// found an existing open incident ads alert to it

		if linkErr := e.incidentRepo.AddAlert(existingIncident.ID, alert.ID); linkErr != nil {
			return fmt.Errorf("failed to link alert to existing incident: %w", linkErr)
		}

		if isMorSevere(alert.Severity, existingIncident.Severity) {
			existingIncident.Severity = alert.Severity
		}

		fmt.Printf("Correlation: alert %s -> exisitng incident %s\n", alert.AlertType, existingIncident.ID)

		return nil
	}

	// no existing incide foudn -create a nwe on

	incident := &models.Incident{
		Base:      models.Base{ID: uuid.New()},
		OrgID:     alert.OrgID,
		Title:     buildIncidentTitle(alert),
		Severity:  alert.Severity,
		Status:    "open",
		StartedAt: alert.FiredAt,
	}

	if err := e.incidentRepo.Create(incident); err != nil {
		return fmt.Errorf("failed to create new incident: %w", err)
	}

	if err := e.incidentRepo.AddAlert(incident.ID, alert.ID); err != nil {
		return fmt.Errorf("failed to link alert to new incident: %w", err)
	}

	fmt.Printf("Correlation: alert %s -> new incident %s (%s)\n", alert.ID, incident.ID, incident.Title)

	return nil
}

// gnerate a humna readable incidinet title
func buildIncidentTitle(alert models.Alert) string {
	return fmt.Sprintf("%s severity: %s", strings.Title(alert.Severity), alert.AlertType)
}

// ismoreserver returns ture if newSev is more server than curent.
func isMorSevere(newSev, currentSev string) bool {
	order := map[string]int{
		"critical": 4,
		"high":     3,
		"medium":   2,
		"low":      1,
	}

	return order[newSev] > order[currentSev]
}
