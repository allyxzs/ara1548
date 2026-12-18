package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var disclaimer = map[string]string{
	"en": "Educational explainer only — not legal advice. It does not replace a lawyer, a union or an official body; rules vary by category and jurisdiction, so check official sources.",
	"pt": "Explicador educacional apenas — não é orientação jurídica. Não substitui advogado, sindicato ou órgão oficial; as regras variam por categoria e jurisdição, confira fontes oficiais.",
	"es": "Explicador educativo solamente — no es asesoramiento jurídico. No sustituye a un abogado, un sindicato ni un organismo oficial; las reglas varían por categoría y jurisdicción, consulte fuentes oficiales.",
}

func printReports(reports []Report, lang string) {
	titles := map[string]string{
		"en": "ARA 1548 — Strike Rights Explainer (demo, 2026-12-18)",
		"pt": "ARA 1548 — Explicador do Direito de Greve (demo, 2026-12-18)",
		"es": "ARA 1548 — Explicador del Derecho de Huelga (demo, 2026-12-18)",
	}
	fmt.Println(titles[lang])
	for _, r := range reports {
		var marks []string
		for _, c := range r.Checklist {
			mark := map[string]string{"ok": "OK", "warn": "!", "missing": "X"}[c.Status]
			marks = append(marks, c.Code+"="+mark)
		}
		fmt.Printf("- %-22s %-9s notice %3dh/%dh earliest %s planned %s score %3d%% %s\n",
			r.Activity, r.Category, r.NoticeHours, r.RequiredNoticeHours,
			r.EarliestStart, r.PlannedStart, r.ScorePercent, r.Verdict)
		fmt.Printf("  %s\n", strings.Join(marks, " "))
	}
	fmt.Println(disclaimer[lang])
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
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
		fmt.Println("ara1548 1.0.0")
	case "demo":
		reports, err := ExplainAll(DemoScenarios())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printReports(reports, lang)
	case "explain", "explicar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1548 explain exemplo/cenario.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req explainRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		reports, err := ExplainAll(req.Scenarios)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printReports(reports, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoScenarios())), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | explain <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
