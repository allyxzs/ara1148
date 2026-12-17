package main

import "fmt"

func Grafico() string {
	p := BuildPlan(DemoInput())
	bars := ""
	for i, s := range p.Steps {
		h := s.Minutes * 70
		x := 60 + i*130
		y := 290 - h
		bars += fmt.Sprintf(`<rect x="%d" y="%d" width="92" height="%d" rx="12" fill="#ff7a59"/><text x="%d" y="%d" text-anchor="middle" font-size="15" fill="#fff4ec">%d min</text><text x="%d" y="316" text-anchor="middle" font-size="11" fill="#c9a294">%s</text>`,
			x, y, h, x+46, y-8, s.Minutes, x+46, s.Name)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="350" viewBox="0 0 760 350"><rect width="760" height="350" rx="18" fill="#2a141c"/><text x="32" y="42" font-family="sans-serif" font-size="21" font-weight="bold" fill="#fff4ec">ARA 1148 · Timed daily plan (demo, %d min)</text><line x1="40" y1="290" x2="720" y2="290" stroke="#5a3040"/>%s</svg>`+"\n", p.TotalMinutes, bars)
}
