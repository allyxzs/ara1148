package main

// ARA 1148 core: practical oral-care support (kit gaps + timed plan).

type Input struct {
	Goal          string   `json:"goal"`
	Owned         []string `json:"owned"`
	MinutesPerDay int      `json:"minutesPerDay"`
	Sensitive     bool     `json:"sensitive"`
	Braces        bool     `json:"braces"`
	DryMouth      bool     `json:"dryMouth"`
	Pain          bool     `json:"pain"`
	Swelling      bool     `json:"swelling"`
}

var Essentials = []string{"soft_brush", "fluoride_paste", "floss", "interdental_brush", "tongue_cleaner", "timer"}

type Step struct {
	Name    string `json:"name"`
	Minutes int    `json:"minutes"`
	When    string `json:"when"`
}

type Plan struct {
	KitOwned        []string `json:"kitOwned"`
	KitMissing      []string `json:"kitMissing"`
	Steps           []Step   `json:"steps"`
	TotalMinutes    int      `json:"totalMinutes"`
	Weekly          []string `json:"weekly"`
	Recommendations []string `json:"recommendations"`
	Disclaimer      string   `json:"disclaimer"`
	Summary         Summary  `json:"summary"`
}

type Summary struct {
	Stat1 string `json:"stat1"`
	Stat2 int    `json:"stat2"`
	Stat3 int    `json:"stat3"`
	Stat4 int    `json:"stat4"`
}

func BuildPlan(in Input) Plan {
	owned := map[string]bool{}
	for _, o := range in.Owned {
		owned[o] = true
	}
	var have, missing []string
	for _, e := range Essentials {
		if owned[e] {
			have = append(have, e)
		} else {
			missing = append(missing, e)
		}
	}
	if have == nil {
		have = []string{}
	}
	if missing == nil {
		missing = []string{}
	}
	mins := in.MinutesPerDay
	if mins <= 0 {
		mins = 8
	}
	// Base routine: morning brush 2, evening floss 2 + brush 2, tongue 1, interdental 1.
	steps := []Step{
		{"brush_morning", 2, "morning"},
		{"floss_evening", 2, "evening"},
		{"brush_evening", 2, "evening"},
		{"tongue_cleaner", 1, "evening"},
		{"interdental", 1, "evening"},
	}
	if in.Braces {
		steps = append(steps, Step{"around_brackets", 2, "after_meals"})
	}
	total := 0
	for _, s := range steps {
		total += s.Minutes
	}
	// Trim optional steps (from the end) until the plan fits the minutes available.
	for total > mins && len(steps) > 3 {
		total -= steps[len(steps)-1].Minutes
		steps = steps[:len(steps)-1]
	}
	recs := []string{}
	if in.Pain || in.Swelling {
		recs = append(recs, "see_dentist_promptly")
	}
	if len(missing) > 0 {
		recs = append(recs, "complete_kit")
	}
	if in.Sensitive {
		recs = append(recs, "gentle_pressure", "sensitivity_paste")
	}
	if in.Braces {
		recs = append(recs, "interdental_daily", "avoid_sticky_foods")
	}
	if in.DryMouth {
		recs = append(recs, "sip_water", "tell_dentist_dry_mouth")
	}
	if total > mins {
		recs = append(recs, "plan_exceeds_minutes_start_with_brushing")
	}
	if len(recs) == 0 {
		recs = append(recs, "keep_routine")
	}
	return Plan{
		KitOwned: have, KitMissing: missing, Steps: steps, TotalMinutes: total,
		Weekly:          []string{"replace_brush_every_3_months", "check_kit_weekly", "book_checkup_as_dentist_advises"},
		Recommendations: recs,
		Disclaimer:      "Not medical advice. Pain, swelling, fever or bleeding that does not stop: see a dentist promptly.",
		Summary:         Summary{Stat1: itoa(len(have)) + "/" + itoa(len(Essentials)), Stat2: len(missing), Stat3: total, Stat4: len(steps)},
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

func DemoInput() Input {
	return Input{Goal: "build_habit", Owned: []string{"soft_brush", "fluoride_paste", "floss", "timer"},
		MinutesPerDay: 8, Sensitive: true}
}
