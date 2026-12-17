package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{"en": "ARA 1300 — Local History Curator (demo, 2026-12-17)", "pt": "ARA 1300 — Curador de História Local (demo, 2026-12-17)", "es": "ARA 1300 — Curador de Historia Local (demo, 2026-12-17)"}
	fmt.Println(titles[lang])
	for _, c := range s.Ranking {
		fmt.Printf("- %-34s %d  %-8s priority %5.1f  %-7s %v\n", c.Title, c.Year, c.Type, c.Priority, c.Level, c.Actions)
	}
	fmt.Printf("%d items · span %d years (%d-%d) · mean priority %.1f · %d urgent · %d not digitized\n",
		s.Count, s.SpanYears, s.OldestYear, s.OldestYear+s.SpanYears, s.MeanPriority, s.Urgent, s.NotDigitized)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1300 1.0.0")
	case "demo":
		s, err := Curate(DemoItems())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "curate", "curar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1300 curate exemplo/acervo.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req curateRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Curate(req.Items)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoItems())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | curate <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
