package notify

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/google/uuid"

	"ipd/internal/store"
	n "ipd/pkg/notify"
)

// EnqueueDischargeNotices queues email/SMS after a successful discharge (best-effort; errors are logged).
func EnqueueDischargeNotices(ctx context.Context, svc *Service, tenantSlug string, patient store.Patient, hospitalID, encounterID uuid.UUID) {
	if svc == nil || !n.DischargeNotificationsEnabled() {
		return
	}
	keyBase := fmt.Sprintf("discharge-%s", encounterID.String())
	name := strings.TrimSpace(patient.DisplayName)
	if name == "" {
		name = "Patient"
	}

	if patient.ContactEmail != nil {
		email := strings.TrimSpace(*patient.ContactEmail)
		if email != "" {
			_, err := svc.Enqueue(ctx, n.EnqueueRequest{
				TenantSlug:     tenantSlug,
				IdempotencyKey: keyBase + "-email",
				Channel:        n.ChannelEmail,
				Recipient:      email,
				Subject:        "Discharge summary ready",
				Body: fmt.Sprintf(
					"Hello %s,\n\nYour discharge for encounter %s is complete. "+
						"Sign in to the hospital portal or contact the front desk for your discharge summary.\n",
					name, encounterID.String()[:8]+"…",
				),
				Payload: map[string]any{
					"event":        "discharge.completed",
					"hospital_id":  hospitalID.String(),
					"encounter_id": encounterID.String(),
					"patient_id":   patient.ID.String(),
				},
			})
			if err != nil {
				log.Printf("[notify:discharge] enqueue email: %v", err)
			}
		}
	}

	if patient.PhoneNorm != nil {
		phone := strings.TrimSpace(*patient.PhoneNorm)
		if phone != "" {
			_, err := svc.Enqueue(ctx, n.EnqueueRequest{
				TenantSlug:     tenantSlug,
				IdempotencyKey: keyBase + "-sms",
				Channel:        n.ChannelSMS,
				Recipient:      phone,
				Body: fmt.Sprintf(
					"%s: your discharge is complete. View summary in the patient portal or ask at reception.",
					name,
				),
				Payload: map[string]any{
					"event":        "discharge.completed",
					"hospital_id":  hospitalID.String(),
					"encounter_id": encounterID.String(),
					"patient_id":   patient.ID.String(),
				},
			})
			if err != nil {
				log.Printf("[notify:discharge] enqueue sms: %v", err)
			}
		}
	}
}
