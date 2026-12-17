package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG draws the collection timeline (deterministic, sepia neon).
func ChartSVG(items []Item) string {
	s, err := Curate(items)
	if err != nil {
		return ""
	}
	colors := map[string]string{"document": "#f59e0b", "photo": "#fbbf24", "object": "#d97706", "audio": "#fde68a", "building": "#b45309"}
	minY, maxY := s.Timeline[0].Year, s.Timeline[len(s.Timeline)-1].Year
	if maxY == minY {
		maxY = minY + 1
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="980" height="380" viewBox="0 0 980 380">` + "\n")
	b.WriteString(`<rect width="100%" height="100%" fill="#171006"/>` + "\n")
	b.WriteString(`<text x="36" y="44" fill="#fff7e6" font-family="sans-serif" font-size="24" font-weight="bold">ARA 1300 — local history timeline / linha do tempo</text>` + "\n")
	b.WriteString(`<line x1="60" y1="200" x2="920" y2="200" stroke="#f59e0b" stroke-width="4" stroke-linecap="round"/>` + "\n")
	types := []string{}
	for t := range s.ByType {
		types = append(types, t)
	}
	sort.Strings(types)
	for i, c := range s.Timeline {
		x := 60 + float64(c.Year-minY)/float64(maxY-minY)*860
		col := colors[c.Type]
		if col == "" {
			col = "#f59e0b"
		}
		r := 8 + c.Priority/12
		up := i%2 == 0
		yText, yYear := 150.0, 128.0
		if !up {
			yText, yYear = 258, 282
		}
		fmt.Fprintf(&b, "<line x1=\"%.1f\" y1=\"200\" x2=\"%.1f\" y2=\"%.0f\" stroke=\"%s\" stroke-width=\"2\"/>\n", x, x, yText+8, col)
		fmt.Fprintf(&b, "<circle cx=\"%.1f\" cy=\"200\" r=\"%.1f\" fill=\"%s\" stroke=\"#fff7e6\" stroke-width=\"2\"/>\n", x, r, col)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.0f\" text-anchor=\"middle\" fill=\"#fde68a\" font-family=\"sans-serif\" font-size=\"15\" font-weight=\"bold\">%d</text>\n", x, yYear, c.Year)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.0f\" text-anchor=\"middle\" fill=\"#fff7e6\" font-family=\"sans-serif\" font-size=\"13\">%s</text>\n", x, yText, shortTitle(c.Title))
	}
	for i, t := range types {
		fmt.Fprintf(&b, "<circle cx=\"%d\" cy=\"342\" r=\"7\" fill=\"%s\"/><text x=\"%d\" y=\"347\" fill=\"#e7d3ac\" font-family=\"sans-serif\" font-size=\"14\">%s (%d)</text>\n",
			70+i*170, colors[t], 84+i*170, t, s.ByType[t])
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func shortTitle(t string) string {
	r := []rune(t)
	if len(r) > 26 {
		return string(r[:25]) + "…"
	}
	return t
}
