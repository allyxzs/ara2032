package main

import (
	"strings"
	"testing"
)

func TestDemoAudit(t *testing.T) {
	d := Demo()
	if d.Metrics["sensors"] != 5 || d.Metrics["rules"] != 6 {
		t.Fatalf("counts wrong: %v", d.Metrics)
	}
	if d.Metrics["conflicts"] != 1 {
		t.Fatalf("heater on/off conflict not found: %v", d.Metrics)
	}
	if len(d.Items) != 4 {
		t.Fatalf("expected 4 scenarios, got %d", len(d.Items))
	}
}
func TestFallbackCoverage(t *testing.T) {
	d := Demo()
	if d.Metrics["fallback_coverage_pct"] < 66 || d.Metrics["fallback_coverage_pct"] > 67 {
		t.Fatalf("coverage wrong: %v", d.Metrics)
	}
	if d.Metrics["uncovered_critical"] != 0 {
		t.Fatalf("critical rules all have fallbacks in demo: %v", d.Metrics)
	}
}
func TestUncoveredCriticalPenalized(t *testing.T) {
	r, err := Analyze([]byte(`{"sensors":[{"name":"smoke","kind":"smoke","critical":true}],
	 "rules":[{"name":"Alarm","sensor":"smoke","target":"alarm","effect":"on","fallback":""}],
	 "scenarios":[{"name":"Smoke offline","offline":["smoke"]},{"name":"All online","offline":[]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if r.Metrics["uncovered_critical"] != 1 || r.Items[0].Name != "Smoke offline" || r.Items[0].Status != "critical" {
		t.Fatalf("uncovered critical not penalized: %+v %v", r.Items, r.Metrics)
	}
}
func TestUnknownSensorRejected(t *testing.T) {
	_, err := Analyze([]byte(`{"sensors":[{"name":"a","kind":"x","critical":false}],
	 "rules":[{"name":"R","sensor":"ghost","target":"t","effect":"on","fallback":"f"}]}`))
	if err == nil || !strings.Contains(err.Error(), "unknown sensor") {
		t.Fatalf("expected unknown sensor error, got %v", err)
	}
}
func TestInvalidInputs(t *testing.T) {
	for _, bad := range []string{`{}`, `{"sensors":[{"name":"a"}],"rules":[{"name":"R","sensor":"a","target":"t","effect":"blink","fallback":""}]}`} {
		if _, err := Analyze([]byte(bad)); err == nil {
			t.Fatalf("expected error for %s", bad)
		}
	}
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG(Demo()) != ChartSVG(Demo()) || !strings.Contains(ChartSVG(Demo()), "ARA 2032") {
		t.Fatal("chart not deterministic")
	}
}
