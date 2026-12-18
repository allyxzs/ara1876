package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoBestIsEfficient(t *testing.T) {
	r := Analyze(DemoPayload())
	if r.Best != "Walk" && r.Best != "Bike" && r.Best != "Metro" {
		t.Fatalf("unexpected best %s", r.Best)
	}
}
func TestShiftSavesCarbonAndSpace(t *testing.T) {
	p := DemoPayload()
	p.ShiftPct = 0
	zero := Analyze(p)
	p.ShiftPct = 50
	more := Analyze(p)
	if zero.Primary != "0.0 t" || more.Primary == zero.Primary {
		t.Fatalf("shift should save carbon: %s vs %s", zero.Primary, more.Primary)
	}
}
func TestWarnings(t *testing.T) {
	r := Analyze(DemoPayload())
	joined := strings.Join(r.Warnings, ",")
	if !strings.Contains(joined, "car_space") || !strings.Contains(joined, "slow_bus") {
		t.Fatalf("warnings %v", r.Warnings)
	}
}
func TestCarIsHungry(t *testing.T) {
	r := Analyze(DemoPayload())
	if r.Items[0].Verdict != "hungry" {
		t.Fatalf("car verdict %s", r.Items[0].Verdict)
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "<svg") {
		t.Fatal("grafico")
	}
}
func keysOf(code string) map[string]bool {
	re := regexp.MustCompile(code + `:\{([^}]*)\}`)
	m := re.FindStringSubmatch(page)
	keys := map[string]bool{}
	for _, km := range regexp.MustCompile(`(\w+):"`).FindAllStringSubmatch(m[1], -1) {
		keys[km[1]] = true
	}
	return keys
}
func TestTrilingualKeys(t *testing.T) {
	en, pt, es := keysOf("en"), keysOf("pt"), keysOf("es")
	if len(en) != len(pt) || len(en) != len(es) {
		t.Fatalf("key counts %d %d %d", len(en), len(pt), len(es))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("missing %s", k)
		}
	}
	if !strings.Contains(page, "localStorage") || !strings.Contains(page, `||"en"`) {
		t.Fatal("selector/default")
	}
}
func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s missing link %s", f, other)
			}
		}
	}
}
