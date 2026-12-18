package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

const agent = "ara1876"
const port = 18760
const accent = "#4ade80"
const metricLabel = "Emissions t/day"
const demoJSON = `{"shift_pct": 20, "modes": [{"name": "Car", "trips": 42000, "avg_km": 8.5, "speed_kmh": 24, "space_m2": 12.5, "co2_g_pkm": 171, "cost_per_trip": 9.8}, {"name": "Bus", "trips": 26000, "avg_km": 7.2, "speed_kmh": 17, "space_m2": 1.8, "co2_g_pkm": 68, "cost_per_trip": 4.4}, {"name": "Metro", "trips": 31000, "avg_km": 9.6, "speed_kmh": 34, "space_m2": 0.9, "co2_g_pkm": 29, "cost_per_trip": 4.4}, {"name": "Bike", "trips": 12000, "avg_km": 3.4, "speed_kmh": 15, "space_m2": 1.2, "co2_g_pkm": 0, "cost_per_trip": 0.6}, {"name": "Walk", "trips": 18000, "avg_km": 1.1, "speed_kmh": 4.8, "space_m2": 0.8, "co2_g_pkm": 0, "cost_per_trip": 0}]}`

type Mode struct {
	Name       string  `json:"name"`
	Trips      float64 `json:"trips"`
	AvgKm      float64 `json:"avg_km"`
	SpeedKmh   float64 `json:"speed_kmh"`
	SpaceM2    float64 `json:"space_m2"`
	CO2        float64 `json:"co2_g_pkm"`
	CostPerTrip float64 `json:"cost_per_trip"`
}
type Payload struct {
	ShiftPct float64 `json:"shift_pct"`
	Modes    []Mode  `json:"modes"`
}
type Item struct {
	Name    string  `json:"name"`
	Score   float64 `json:"score"`
	Verdict string  `json:"verdict"`
	Detail  string  `json:"detail"`
	Metric  float64 `json:"metric"`
}
type Result struct {
	Best      string   `json:"best"`
	Primary   string   `json:"primary"`
	Secondary string   `json:"secondary"`
	Items     []Item   `json:"items"`
	Warnings  []string `json:"warnings"`
}

func clamp(x float64) float64 { return math.Max(0, math.Min(100, x)) }
func round1(x float64) float64 { return math.Round(x*10) / 10 }

// Analyze scores each mode and simulates shifting car trips to bus (60%) and bike (40%).
func Analyze(p Payload) Result {
	items := []Item{}
	warnSet := map[string]bool{}
	var car *Mode
	var bus *Mode
	var bike *Mode
	totalSpace := 0.0
	for i := range p.Modes {
		m := &p.Modes[i]
		totalSpace += m.Trips * m.SpaceM2
		switch m.Name {
		case "Car":
			car = m
		case "Bus":
			bus = m
		case "Bike":
			bike = m
		}
	}
	best := "—"
	bestScore := -1.0
	for _, m := range p.Modes {
		pkm := m.Trips * m.AvgKm
		emissionsT := pkm * m.CO2 / 1e6
		space := m.Trips * m.SpaceM2
		score := round1(clamp(110 - m.SpaceM2*4 - m.CO2*0.25 - m.CostPerTrip*1.5 + m.SpeedKmh*0.4))
		verdict := "balanced"
		if score >= 70 {
			verdict = "efficient"
		} else if score < 35 {
			verdict = "hungry"
		}
		if score > bestScore {
			bestScore = score
			best = m.Name
		}
		items = append(items, Item{Name: m.Name, Score: score, Verdict: verdict,
			Metric: round1(emissionsT*10) / 10,
			Detail: fmt.Sprintf("%.0f trips · %.1f km · %.0f km/h · %.1f m²/person · %.1f t CO2/day", m.Trips, m.AvgKm, m.SpeedKmh, m.SpaceM2, emissionsT)})
		_ = space
	}
	co2Saved := 0.0
	spaceFreed := 0.0
	if car != nil && bus != nil && bike != nil {
		shifted := car.Trips * p.ShiftPct / 100
		toBus := shifted * 0.6
		toBike := shifted * 0.4
		co2Saved = (shifted*car.AvgKm*car.CO2 - toBus*bus.AvgKm*bus.CO2 - toBike*bike.AvgKm*bike.CO2) / 1e6
		spaceFreed = shifted*car.SpaceM2 - toBus*bus.SpaceM2 - toBike*bike.SpaceM2
		if totalSpace > 0 && car.Trips*car.SpaceM2/totalSpace > 0.5 {
			warnSet["car_space"] = true
		}
		if bus.SpeedKmh < 18 {
			warnSet["slow_bus"] = true
		}
	}
	warnings := []string{}
	for k := range warnSet {
		warnings = append(warnings, k)
	}
	sort.Strings(warnings)
	return Result{Best: best, Primary: fmt.Sprintf("%.1f t", co2Saved),
		Secondary: fmt.Sprintf("%.0f m²", spaceFreed), Items: items, Warnings: warnings}
}

func DemoPayload() Payload {
	var p Payload
	_ = json.Unmarshal([]byte(demoJSON), &p)
	return p
}
func DemoText() string {
	r := Analyze(DemoPayload())
	s := fmt.Sprintf("ARA 1876 — Urban Mobility Lab (demo, 2026-12-18)\n")
	for _, i := range r.Items {
		s += fmt.Sprintf("- %-22s score %5.1f  %-9s %s\n", i.Name, i.Score, i.Verdict, i.Detail)
	}
	w := "none"
	if len(r.Warnings) > 0 {
		w = strings.Join(r.Warnings, ", ")
	}
	s += fmt.Sprintf("Best: %s · %s · %s · warnings: %s\n", r.Best, r.Primary, r.Secondary, w)
	return s
}
