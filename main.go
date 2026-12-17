package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1148 1.0.0")
	case "demo":
		p := BuildPlan(DemoInput())
		fmt.Println("ARA 1148 Oral Health Support — demo (2026-12-17)")
		fmt.Printf("Kit: %d/%d ready · Missing: %s\n", len(p.KitOwned), len(Essentials), strings.Join(p.KitMissing, ", "))
		fmt.Printf("Plan: %d min/day · Steps today: %d\n", p.TotalMinutes, len(p.Steps))
		fmt.Println("Recommendations: " + strings.Join(p.Recommendations, ", "))
		fmt.Println(p.Disclaimer)
	case "plan":
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		out, _ := json.MarshalIndent(BuildPlan(in), "", "  ")
		fmt.Println(string(out))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(Grafico()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
		} else {
			fmt.Print(Grafico())
		}
	case "serve":
		fmt.Printf("ARA 1148 at http://127.0.0.1:%d\n", Porta)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), Handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Println("Usage: ara1148 demo|plan <file.json>|grafico [out.svg]|serve|--version")
		if cmd != "" {
			os.Exit(2)
		}
	}
}
