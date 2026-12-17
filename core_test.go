package main

import "testing"

func TestCurateDemo(t *testing.T) {
	s, err := Curate(DemoItems())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 8 || s.OldestYear != 1887 || s.SpanYears != 124 {
		t.Fatalf("count/oldest/span: %+v", s)
	}
	if s.Timeline[0].Year != 1887 || s.Timeline[s.Count-1].Year != 2011 {
		t.Fatal("timeline not chronological")
	}
	for i := 1; i < len(s.Ranking); i++ {
		if s.Ranking[i-1].Priority < s.Ranking[i].Priority {
			t.Fatal("ranking not by priority")
		}
	}
	if s.NotDigitized != 4 {
		t.Fatalf("not digitized = %d", s.NotDigitized)
	}
}

func TestPriorityAndEra(t *testing.T) {
	fragile := Item{Title: "x", Year: 1880, Significance: 10, Fragility: 10, Provenance: 0, Digitized: false}
	if Priority(fragile) != 100 || Level(100) != "urgent" {
		t.Fatalf("max priority = %v", Priority(fragile))
	}
	safe := Item{Title: "y", Year: 2020, Significance: 0, Fragility: 0, Provenance: 10, Digitized: true}
	if Priority(safe) != 0 || Level(0) != "low" {
		t.Fatal("min priority")
	}
	for year, era := range map[int]string{1887: "before_1900", 1924: "1900_1949", 1965: "1950_1999", 2011: "2000_plus"} {
		if Era(year) != era {
			t.Fatalf("Era(%d) != %s", year, era)
		}
	}
}

func TestValidation(t *testing.T) {
	if _, err := Curate(nil); err == nil {
		t.Fatal("empty collection accepted")
	}
	if _, err := Curate([]Item{{Title: "x", Year: 3000}}); err == nil {
		t.Fatal("future year accepted")
	}
	if _, err := Curate([]Item{{Title: "x", Year: 1900, Fragility: 11}}); err == nil {
		t.Fatal("score > 10 accepted")
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG(DemoItems()) != ChartSVG(DemoItems()) {
		t.Fatal("chart not deterministic")
	}
}
