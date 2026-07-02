// Package validation implements the Validation Pipeline (E06): risk-based
// routing, canary publishing with monitoring, sandboxed execution and the
// human review queue, all orchestrated over Kafka events (ADR-009).
package validation

import eventsv1 "github.com/aes-platform/aes/gen/events/v1"

// Mode is a validation strategy per ADR-009.
type Mode string

const (
	ModeCanary      Mode = "canary"
	ModeSandbox     Mode = "sandbox"
	ModeHumanReview Mode = "human_review"
)

// RouteByRisk maps candidate risk to a validation mode (E06-F01-T01).
// Unknown risk fails safe into human review.
func RouteByRisk(risk eventsv1.RiskLevel) Mode {
	switch risk {
	case eventsv1.RiskLevel_RISK_LEVEL_LOW:
		return ModeCanary
	case eventsv1.RiskLevel_RISK_LEVEL_MEDIUM:
		return ModeSandbox
	default:
		return ModeHumanReview
	}
}
