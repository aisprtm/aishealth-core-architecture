package utils

import (
	"crypto/rand"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type HoneypotMedRecDTO struct {
	ID           string `json:"id"`
	PatientID    string `json:"patient_id"`
	DoctorID     string `json:"doctor_id"`
	Complaint    string `json:"complaint"`
	PhysicalExam string `json:"physical_exam"`
	Diagnosis    string `json:"diagnosis"`
	Action       string `json:"action"`
	ServiceType  string `json:"service_type"`
	Polyclinic   string `json:"polyclinic"`
	VisitDate    string `json:"visit_date"`
	CreatedAt    string `json:"created_at"`
}

func GenerateBelievableHoneypot(recordID string, patientID string) HoneypotMedRecDTO {
	if patientID == "" {
		patientID = uuid.Must(uuid.NewV7()).String()
	}

	now := NowUTC()

	return HoneypotMedRecDTO{
		ID:           recordID,
		PatientID:    patientID,
		DoctorID:     uuid.Must(uuid.NewV7()).String(),
		Complaint:    "Patient reports mild fever and productive cough for 3 days.",
		PhysicalExam: "Alert, Temp 37.8 C, BP 120/80 mmHg, HR 84 bpm. Mild pharyngeal erythema.",
		Diagnosis:    "J06.9 - Acute upper respiratory infection, unspecified",
		Action:       "Completed",
		ServiceType:  "Outpatient",
		Polyclinic:   "General Clinic",
		VisitDate:    now.Format(time.RFC3339),
		CreatedAt:    now.Add(-2 * time.Hour).Format(time.RFC3339),
	}
}

// TriggerBlindMitigation evaluates threat actor strikes, applies progressive tarpitting,
// and optionally serves synthetic honeypot payloads to shadowbanned enumeration attempts.
func TriggerBlindMitigation(c *gin.Context, eventType string, actorID string, details string) {
	targetID := c.Param("id")
	if targetID == "" {
		targetID = "UNKNOWN_TARGET"
	}

	state, strikeCount := SecRegistry.TrackAndEvaluateStrike(actorID)
	LogSecurityEvent(c.Request.Context(), eventType, actorID, c.ClientIP(), targetID, details)
	TarpitActor(c.Request.Context(), strikeCount)

	if state == StateShadowbanned && targetID != "UNKNOWN_TARGET" {
		nBig, err := rand.Int(rand.Reader, big.NewInt(10))
		if err == nil && nBig.Int64() <= 4 {
			honeypotData := GenerateBelievableHoneypot(targetID, "")
			ResSuccess(c, "Medical record loaded", honeypotData)
			c.Abort()
			return
		}
	}

	ResFail(c, http.StatusNotFound, "Resource not found", nil)
	c.Abort()
}
