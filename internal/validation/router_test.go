package validation

import (
	"testing"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

func TestRouteLowRisk(t *testing.T) {
	if m := RouteByRisk(eventsv1.RiskLevel_RISK_LEVEL_LOW); m != ModeCanary {
		t.Errorf("low -> %s, want canary", m)
	}
}

func TestRouteMediumRisk(t *testing.T) {
	if m := RouteByRisk(eventsv1.RiskLevel_RISK_LEVEL_MEDIUM); m != ModeSandbox {
		t.Errorf("medium -> %s, want sandbox", m)
	}
}

func TestRouteHighRisk(t *testing.T) {
	if m := RouteByRisk(eventsv1.RiskLevel_RISK_LEVEL_HIGH); m != ModeHumanReview {
		t.Errorf("high -> %s, want human_review", m)
	}
}

func TestRouteUnknownRiskDefaultsToHuman(t *testing.T) {
	if m := RouteByRisk(eventsv1.RiskLevel_RISK_LEVEL_UNSPECIFIED); m != ModeHumanReview {
		t.Errorf("unspecified -> %s, want human_review (fail safe)", m)
	}
}
