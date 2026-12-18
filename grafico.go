package main

import "fmt"

func GraficoSVG() string {
	r := Analyze(DemoPayload())
	mx := 1.0
	for _, i := range r.Items {
		if i.Metric > mx {
			mx = i.Metric
		}
	}
	h := 90 + len(r.Items)*46
	s := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" font-family=\"sans-serif\">\n", h)
	s += fmt.Sprintf("<rect width=\"760\" height=\"%d\" fill=\"#0b1020\"/>\n", h)
	s += fmt.Sprintf("<text x=\"28\" y=\"40\" fill=\"#eef2ff\" font-size=\"22\" font-weight=\"700\">ARA %d — %s</text>\n", 1876, metricLabel)
	for k, i := range r.Items {
		y := 64 + k*46
		wdt := 430 * i.Metric / mx
		if wdt < 4 {
			wdt = 4
		}
		s += fmt.Sprintf("<text x=\"28\" y=\"%d\" fill=\"#aab6d3\" font-size=\"15\">%s</text>\n", y+20, i.Name)
		s += fmt.Sprintf("<rect x=\"240\" y=\"%d\" width=\"%.1f\" height=\"26\" rx=\"13\" fill=\"%s\"/>\n", y, wdt, accent)
		s += fmt.Sprintf("<text x=\"%.1f\" y=\"%d\" fill=\"#eef2ff\" font-size=\"15\">%.1f</text>\n", 250+wdt, y+20, i.Metric)
	}
	s += "</svg>\n"
	return s
}
