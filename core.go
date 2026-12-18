package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

const demoJSON = "{\"sensors\": [{\"name\": \"front-door\", \"kind\": \"contact\", \"critical\": true}, {\"name\": \"smoke-hall\", \"kind\": \"smoke\", \"critical\": true}, {\"name\": \"temp-living\", \"kind\": \"temperature\", \"critical\": false}, {\"name\": \"leak-bath\", \"kind\": \"water\", \"critical\": true}, {\"name\": \"motion-yard\", \"kind\": \"motion\", \"critical\": false}], \"rules\": [{\"name\": \"Lock at night\", \"sensor\": \"front-door\", \"target\": \"lock\", \"effect\": \"on\", \"fallback\": \"keypad code\"}, {\"name\": \"Smoke alarm\", \"sensor\": \"smoke-hall\", \"target\": \"alarm\", \"effect\": \"on\", \"fallback\": \"battery siren\"}, {\"name\": \"Heat on cold\", \"sensor\": \"temp-living\", \"target\": \"heater\", \"effect\": \"on\", \"fallback\": \"\"}, {\"name\": \"Heat off warm\", \"sensor\": \"temp-living\", \"target\": \"heater\", \"effect\": \"off\", \"fallback\": \"\"}, {\"name\": \"Shut water on leak\", \"sensor\": \"leak-bath\", \"target\": \"valve\", \"effect\": \"off\", \"fallback\": \"manual valve\"}, {\"name\": \"Yard light\", \"sensor\": \"motion-yard\", \"target\": \"yard-light\", \"effect\": \"on\", \"fallback\": \"timer\"}], \"scenarios\": [{\"name\": \"Door sensor offline\", \"offline\": [\"front-door\"]}, {\"name\": \"Smoke + leak offline\", \"offline\": [\"smoke-hall\", \"leak-bath\"]}, {\"name\": \"Comfort sensors offline\", \"offline\": [\"temp-living\", \"motion-yard\"]}, {\"name\": \"All online\", \"offline\": []}]}"

type Item struct {
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Status string  `json:"status"`
	Detail string  `json:"detail"`
}
type Result struct {
	Agent         string             `json:"agent"`
	ReferenceDate string             `json:"reference_date"`
	Metrics       map[string]float64 `json:"metrics"`
	Items         []Item             `json:"items"`
	Notes         []string           `json:"notes"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
func statusOf(score float64) string {
	if score >= 70 {
		return "good"
	}
	if score >= 45 {
		return "watch"
	}
	return "critical"
}

type sensor struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Critical bool   `json:"critical"`
}
type rule struct {
	Name     string `json:"name"`
	Sensor   string `json:"sensor"`
	Target   string `json:"target"`
	Effect   string `json:"effect"`
	Fallback string `json:"fallback"`
}
type scenario struct {
	Name    string   `json:"name"`
	Offline []string `json:"offline"`
}
type input struct {
	Sensors   []sensor   `json:"sensors"`
	Rules     []rule     `json:"rules"`
	Scenarios []scenario `json:"scenarios"`
}

func Analyze(data []byte) (Result, error) {
	var in input
	if err := json.Unmarshal(data, &in); err != nil {
		return Result{}, fmt.Errorf("invalid JSON: %w", err)
	}
	if len(in.Sensors) == 0 || len(in.Rules) == 0 {
		return Result{}, fmt.Errorf("sensors and rules must not be empty")
	}
	byName := map[string]sensor{}
	for _, s := range in.Sensors {
		if s.Name == "" {
			return Result{}, fmt.Errorf("sensor without name")
		}
		if _, dup := byName[s.Name]; dup {
			return Result{}, fmt.Errorf("duplicate sensor %q", s.Name)
		}
		byName[s.Name] = s
	}
	// Conflicts: same sensor+target with opposite effects.
	conflicts := 0
	seen := map[string]string{}
	for _, r := range in.Rules {
		if _, ok := byName[r.Sensor]; !ok {
			return Result{}, fmt.Errorf("rule %q references unknown sensor %q", r.Name, r.Sensor)
		}
		if r.Effect != "on" && r.Effect != "off" {
			return Result{}, fmt.Errorf("rule %q effect must be on/off", r.Name)
		}
		key := r.Sensor + "|" + r.Target
		if prev, ok := seen[key]; ok && prev != r.Effect {
			conflicts++
		}
		seen[key] = r.Effect
	}
	withFallback, uncoveredCritical := 0, 0
	for _, r := range in.Rules {
		if strings.TrimSpace(r.Fallback) != "" {
			withFallback++
		} else if byName[r.Sensor].Critical {
			uncoveredCritical++
		}
	}
	res := Result{Agent: "ara2032", ReferenceDate: "2026-12-18", Metrics: map[string]float64{}}
	scenarios := in.Scenarios
	if len(scenarios) == 0 {
		scenarios = []scenario{{Name: "All online"}}
	}
	for _, sc := range scenarios {
		offline := map[string]bool{}
		for _, name := range sc.Offline {
			if _, ok := byName[name]; !ok {
				return Result{}, fmt.Errorf("scenario %q references unknown sensor %q", sc.Name, name)
			}
			offline[name] = true
		}
		affected, covered, critDown := 0, 0, 0
		for _, r := range in.Rules {
			if offline[r.Sensor] {
				affected++
				if strings.TrimSpace(r.Fallback) != "" {
					covered++
				} else if byName[r.Sensor].Critical {
					critDown++
				}
			}
		}
		score := 100.0
		if affected > 0 {
			score = 100 - float64(affected-covered)/float64(len(in.Rules))*70 - float64(critDown)*18
		}
		score = clamp(score-float64(conflicts)*4, 0, 100)
		detail := fmt.Sprintf("%d rule(s) affected, %d covered by fallback, %d critical uncovered; %d conflict(s) in notebook",
			affected, covered, critDown, conflicts)
		if len(sc.Offline) > 0 {
			detail = "offline: " + strings.Join(sc.Offline, ", ") + "; " + detail
		}
		res.Items = append(res.Items, Item{Name: sc.Name, Score: round2(score), Status: statusOf(score), Detail: detail})
	}
	sort.Slice(res.Items, func(i, j int) bool { return res.Items[i].Score < res.Items[j].Score })
	res.Metrics["sensors"] = float64(len(in.Sensors))
	res.Metrics["rules"] = float64(len(in.Rules))
	res.Metrics["conflicts"] = float64(conflicts)
	res.Metrics["uncovered_critical"] = float64(uncoveredCritical)
	res.Metrics["fallback_coverage_pct"] = round2(float64(withFallback) / float64(len(in.Rules)) * 100)
	res.Notes = []string{"A rule counts as covered only when a non-empty fallback is written in the notebook."}
	return res, nil
}

func Demo() Result {
	r, err := Analyze([]byte(demoJSON))
	if err != nil {
		panic(err)
	}
	return r
}
