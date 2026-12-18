package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders readiness score bars per demo scenario, with the notice
// period given vs. required. Deterministic byte-for-byte.
func ChartSVG(scenarios []Scenario) string {
	reports, _ := ExplainAll(scenarios)
	rs := append([]Report(nil), reports...)
	sort.SliceStable(rs, func(i, j int) bool { return rs[i].ScorePercent > rs[j].ScorePercent })
	colors := map[string]string{"ready": "#22c55e", "almost_ready": "#facc15", "not_ready": "#ef4444"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 420" role="img" aria-label="Strike readiness score by scenario">` + "\n")
	b.WriteString(`<rect width="880" height="420" fill="#141005"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#fef9c3">ARA 1548 — Strike readiness by scenario (%)</text>` + "\n")
	// scale 0..100% -> x 300..800
	for _, th := range []struct {
		v float64
		l string
	}{{50, "50%"}, {100, "100%"}} {
		x := 300 + th.v/100*500
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="70" x2="%.1f" y2="330" stroke="#facc15" stroke-dasharray="5 5" opacity="0.55"/><text x="%.1f" y="354" font-family="monospace" font-size="13" fill="#fde68a">%s</text>`+"\n", x, x, x-16, th.l))
	}
	for i, r := range rs {
		y := 92 + i*78
		w := float64(r.ScorePercent) / 100 * 500
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#fef3c7">%s</text>`, y+22, r.Activity))
		b.WriteString(fmt.Sprintf(`<rect x="300" y="%d" width="%.1f" height="34" rx="9" fill="%s"/>`, y, w, colors[r.Verdict]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%d%% %s</text>`+"\n", 312+w, y+22, r.ScorePercent, r.Verdict))
		b.WriteString(fmt.Sprintf(`<text x="300" y="%d" font-family="monospace" font-size="13" fill="#d6c48a">notice %dh / required %dh · %s · earliest %s</text>`+"\n",
			y+56, r.NoticeHours, r.RequiredNoticeHours, r.Category, r.EarliestStart))
	}
	b.WriteString(`<text x="40" y="396" font-family="monospace" font-size="13" fill="#a38f4d">Educational model only — not legal advice. Rules vary by category and jurisdiction.</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
