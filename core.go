package main

import (
	"fmt"
	"sort"
)

// Item is one piece of a local-history collection.
type Item struct {
	Title        string  `json:"title"`
	Year         int     `json:"year"`
	Place        string  `json:"place"`
	Type         string  `json:"type"` // photo, document, object, audio, building
	Condition    string  `json:"condition"`
	Significance float64 `json:"significance"` // 0-10 historical/community value
	Fragility    float64 `json:"fragility"`    // 0-10 risk of loss
	Provenance   float64 `json:"provenance"`   // 0-10 documentation quality
	Digitized    bool    `json:"digitized"`
}

type Curated struct {
	Item
	Era       string   `json:"era"`
	Age       int      `json:"age"` // years before the 2026 reference date
	Priority  float64  `json:"priority"`
	Level     string   `json:"level"` // urgent, high, medium, low
	Actions   []string `json:"actions"`
}

type Summary struct {
	Count         int            `json:"count"`
	MeanPriority  float64        `json:"mean_priority"`
	Urgent        int            `json:"urgent"`
	NotDigitized  int            `json:"not_digitized"`
	Oldest        string         `json:"oldest"`
	OldestYear    int            `json:"oldest_year"`
	SpanYears     int            `json:"span_years"`
	ByEra         map[string]int `json:"by_era"`
	ByType        map[string]int `json:"by_type"`
	Timeline      []Curated      `json:"timeline"` // chronological
	Ranking       []Curated      `json:"ranking"`  // by curation priority
}

const referenceYear = 2026

func Era(year int) string {
	switch {
	case year < 1900:
		return "before_1900"
	case year < 1950:
		return "1900_1949"
	case year < 2000:
		return "1950_1999"
	default:
		return "2000_plus"
	}
}

func clamp10(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 10 {
		return 10
	}
	return v
}

// Priority blends significance, fragility, provenance gaps and digitization.
func Priority(it Item) float64 {
	p := clamp10(it.Significance)*4.5 + clamp10(it.Fragility)*3.0 + (10-clamp10(it.Provenance))*1.5
	if !it.Digitized {
		p += 10
	}
	return p // 0-100
}

func Level(p float64) string {
	switch {
	case p >= 75:
		return "urgent"
	case p >= 55:
		return "high"
	case p >= 35:
		return "medium"
	default:
		return "low"
	}
}

func actions(it Item) []string {
	var a []string
	if it.Fragility >= 7 {
		a = append(a, "stabilize")
	}
	if !it.Digitized {
		a = append(a, "digitize")
	}
	if it.Provenance < 5 {
		a = append(a, "research_provenance")
	}
	if it.Significance >= 8 {
		a = append(a, "exhibit")
	}
	a = append(a, "contextualize")
	return a
}

func Curate(items []Item) (Summary, error) {
	if len(items) == 0 {
		return Summary{}, fmt.Errorf("empty collection")
	}
	s := Summary{ByEra: map[string]int{}, ByType: map[string]int{}}
	minY, maxY := items[0].Year, items[0].Year
	for _, it := range items {
		if it.Title == "" || it.Year < 1000 || it.Year > referenceYear {
			return Summary{}, fmt.Errorf("invalid item %q year %d", it.Title, it.Year)
		}
		for _, v := range []float64{it.Significance, it.Fragility, it.Provenance} {
			if v < 0 || v > 10 {
				return Summary{}, fmt.Errorf("scores must be 0-10 for %q", it.Title)
			}
		}
		p := Priority(it)
		c := Curated{Item: it, Era: Era(it.Year), Age: referenceYear - it.Year,
			Priority: p, Level: Level(p), Actions: actions(it)}
		s.Timeline = append(s.Timeline, c)
		s.MeanPriority += p
		if c.Level == "urgent" {
			s.Urgent++
		}
		if !it.Digitized {
			s.NotDigitized++
		}
		if it.Year < minY {
			minY = it.Year
		}
		if it.Year > maxY {
			maxY = it.Year
		}
		s.ByEra[c.Era]++
		s.ByType[it.Type]++
	}
	s.Count = len(items)
	s.MeanPriority /= float64(s.Count)
	s.SpanYears = maxY - minY
	sort.Slice(s.Timeline, func(i, j int) bool {
		if s.Timeline[i].Year != s.Timeline[j].Year {
			return s.Timeline[i].Year < s.Timeline[j].Year
		}
		return s.Timeline[i].Title < s.Timeline[j].Title
	})
	s.Oldest, s.OldestYear = s.Timeline[0].Title, s.Timeline[0].Year
	s.Ranking = append([]Curated{}, s.Timeline...)
	sort.Slice(s.Ranking, func(i, j int) bool {
		if s.Ranking[i].Priority != s.Ranking[j].Priority {
			return s.Ranking[i].Priority > s.Ranking[j].Priority
		}
		return s.Ranking[i].Title < s.Ranking[j].Title
	})
	return s, nil
}

func DemoItems() []Item {
	return []Item{
		{Title: "Ata da fundação da vila", Year: 1887, Place: "Casa de Câmara", Type: "document", Condition: "fragile paper", Significance: 9.6, Fragility: 8.8, Provenance: 7.5, Digitized: false},
		{Title: "Foto da estação ferroviária", Year: 1924, Place: "Estação Central", Type: "photo", Condition: "silver gelatin, fading", Significance: 8.9, Fragility: 7.6, Provenance: 6.0, Digitized: false},
		{Title: "Sino da capela do morro", Year: 1903, Place: "Capela do Morro", Type: "object", Condition: "bronze, stable", Significance: 8.2, Fragility: 3.1, Provenance: 8.4, Digitized: true},
		{Title: "Gravação de depoimento oral", Year: 1978, Place: "Arquivo Municipal", Type: "audio", Condition: "cassette, degrading", Significance: 9.1, Fragility: 9.3, Provenance: 5.2, Digitized: false},
		{Title: "Mapa do loteamento de 1952", Year: 1952, Place: "Cartório", Type: "document", Condition: "folded, torn edges", Significance: 7.4, Fragility: 6.2, Provenance: 8.0, Digitized: true},
		{Title: "Foto aérea do centro", Year: 1965, Place: "Centro", Type: "photo", Condition: "good", Significance: 7.8, Fragility: 4.0, Provenance: 7.1, Digitized: true},
		{Title: "Cartaz da festa do padroeiro", Year: 1998, Place: "Praça Matriz", Type: "document", Condition: "good", Significance: 5.6, Fragility: 3.4, Provenance: 6.8, Digitized: false},
		{Title: "Vídeo da enchente do rio", Year: 2011, Place: "Margem do rio", Type: "audio", Condition: "digital file", Significance: 8.5, Fragility: 5.5, Provenance: 4.4, Digitized: true},
	}
}
