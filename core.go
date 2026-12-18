package main

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// ARA 1548 — Strike Rights Explainer.
//
// Educational model only: it explains, in generic terms, how strike
// requirements are commonly structured (assembly approval, prior negotiation
// attempt, advance notice — longer for essential services —, public notice
// and minimum staffing for essential activities, peaceful picketing).
// It is NOT legal advice and does not replace a lawyer, a union or an
// official body. Rules vary by category and jurisdiction; always check
// official sources for the concrete case.

type Scenario struct {
	Activity             string `json:"activity"`
	NoticeDate           string `json:"notice_date"`   // YYYY-MM-DD, day notice was given
	PlannedStart         string `json:"planned_start"` // YYYY-MM-DD
	AssemblyApproved     bool   `json:"assembly_approved"`
	NegotiationAttempted bool   `json:"negotiation_attempted"`
	EmployerNotified     bool   `json:"employer_notified"`
	PublicNotified       bool   `json:"public_notified"`
	MinimumStaffing      bool   `json:"minimum_staffing"`
	PeacefulPicket       bool   `json:"peaceful_picket"`
}

type CheckItem struct {
	Code   string `json:"code"`
	Status string `json:"status"` // ok | warn | missing
}

type Milestone struct {
	Code string `json:"code"`
	Date string `json:"date"`
}

type Report struct {
	Activity            string      `json:"activity"`
	Category            string      `json:"category"` // essential | sensitive | standard
	Essential           bool        `json:"essential"`
	RequiredNoticeHours int         `json:"required_notice_hours"`
	NoticeHours         int         `json:"notice_hours"`
	NoticeOK            bool        `json:"notice_ok"`
	EarliestStart       string      `json:"earliest_start"`
	PlannedStart        string      `json:"planned_start"`
	Checklist           []CheckItem `json:"checklist"`
	ScorePercent        int         `json:"score_percent"`
	Verdict             string      `json:"verdict"` // ready | almost_ready | not_ready
	Duties              []string    `json:"duties"`
	Timeline            []Milestone `json:"timeline"`
}

// activityCategory classifies an activity key. The essential list follows the
// classic essential-services families (health, water, energy, telecom,
// collective transport, food/medicine distribution, funerals, bank clearing);
// education and public administration are "sensitive" (not essential in this
// model, but public notice matters a lot); the rest are standard.
var activityCategory = map[string]string{
	"hospital_health":       "essential",
	"water_sewage":          "essential",
	"power_gas_fuel":        "essential",
	"telecom":               "essential",
	"public_transport":      "essential",
	"food_distribution":     "essential",
	"medicine_distribution": "essential",
	"funeral_services":      "essential",
	"bank_clearing":         "essential",
	"education":             "sensitive",
	"public_admin":          "sensitive",
	"retail":                "standard",
	"factory":               "standard",
	"office_services":       "standard",
}

// Activities returns the known activity keys, sorted.
func Activities() []string {
	keys := make([]string, 0, len(activityCategory))
	for k := range activityCategory {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// RequiredNoticeHours: essential services need a longer advance notice
// (72h in this educational model) than other activities (48h).
func RequiredNoticeHours(category string) int {
	if category == "essential" {
		return 72
	}
	return 48
}

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q (want YYYY-MM-DD)", s)
	}
	return t, nil
}

// Explain evaluates one scenario against the educational checklist.
func Explain(s Scenario) (Report, error) {
	category, known := activityCategory[s.Activity]
	if !known {
		return Report{}, fmt.Errorf("unknown activity %q (known: %v)", s.Activity, Activities())
	}
	notice, err := parseDate(s.NoticeDate)
	if err != nil {
		return Report{}, err
	}
	planned, err := parseDate(s.PlannedStart)
	if err != nil {
		return Report{}, err
	}
	if planned.Before(notice) {
		return Report{}, fmt.Errorf("planned_start %s is before notice_date %s", s.PlannedStart, s.NoticeDate)
	}
	essential := category == "essential"
	required := RequiredNoticeHours(category)
	noticeHours := int(planned.Sub(notice).Hours())
	noticeOK := noticeHours >= required
	earliest := notice.Add(time.Duration(required) * time.Hour)

	status := func(ok bool) string {
		if ok {
			return "ok"
		}
		return "missing"
	}
	publicStatus := "ok"
	if !s.PublicNotified {
		if essential {
			publicStatus = "missing" // essential services must warn the public
		} else {
			publicStatus = "warn"
		}
	}
	staffingStatus := "ok"
	if !s.MinimumStaffing {
		if essential {
			staffingStatus = "missing" // minimum service must keep running
		} else {
			staffingStatus = "warn"
		}
	}
	checklist := []CheckItem{
		{"assembly", status(s.AssemblyApproved)},
		{"negotiation", status(s.NegotiationAttempted)},
		{"employer_notice", status(s.EmployerNotified)},
		{"notice_period", status(noticeOK)},
		{"public_notice", publicStatus},
		{"minimum_staffing", staffingStatus},
		{"peaceful_picket", status(s.PeacefulPicket)},
	}
	points, missing, warns := 0.0, 0, 0
	for _, c := range checklist {
		switch c.Status {
		case "ok":
			points++
		case "warn":
			points += 0.5
			warns++
		case "missing":
			missing++
		}
	}
	score := int(math.Round(points / float64(len(checklist)) * 100))
	verdict := "ready"
	if missing > 0 {
		verdict = "not_ready"
	} else if warns > 0 {
		verdict = "almost_ready"
	}
	duties := []string{"peaceful", "access"}
	if essential {
		duties = []string{"minimum_service", "notify_public", "peaceful", "access"}
	} else if category == "sensitive" {
		duties = []string{"notify_public", "peaceful", "access"}
	}
	return Report{
		Activity:            s.Activity,
		Category:            category,
		Essential:           essential,
		RequiredNoticeHours: required,
		NoticeHours:         noticeHours,
		NoticeOK:            noticeOK,
		EarliestStart:       earliest.Format("2006-01-02"),
		PlannedStart:        s.PlannedStart,
		Checklist:           checklist,
		ScorePercent:        score,
		Verdict:             verdict,
		Duties:              duties,
		Timeline: []Milestone{
			{"notice_given", s.NoticeDate},
			{"earliest_start", earliest.Format("2006-01-02")},
			{"planned_start", s.PlannedStart},
		},
	}, nil
}

// ExplainAll evaluates several scenarios, preserving input order.
func ExplainAll(scenarios []Scenario) ([]Report, error) {
	if len(scenarios) == 0 {
		return nil, fmt.Errorf("no scenarios provided")
	}
	reports := make([]Report, 0, len(scenarios))
	for _, s := range scenarios {
		r, err := Explain(s)
		if err != nil {
			return nil, err
		}
		reports = append(reports, r)
	}
	return reports, nil
}

// DemoScenarios are fixed, fictional scenarios (reference date 2026-12-18):
// a hospital missing public notice, transport fully ready, retail almost.
func DemoScenarios() []Scenario {
	return []Scenario{
		{Activity: "hospital_health", NoticeDate: "2026-12-15", PlannedStart: "2026-12-19",
			AssemblyApproved: true, NegotiationAttempted: true, EmployerNotified: true,
			PublicNotified: false, MinimumStaffing: true, PeacefulPicket: true},
		{Activity: "public_transport", NoticeDate: "2026-12-14", PlannedStart: "2026-12-18",
			AssemblyApproved: true, NegotiationAttempted: true, EmployerNotified: true,
			PublicNotified: true, MinimumStaffing: true, PeacefulPicket: true},
		{Activity: "retail", NoticeDate: "2026-12-16", PlannedStart: "2026-12-19",
			AssemblyApproved: true, NegotiationAttempted: true, EmployerNotified: true,
			PublicNotified: false, MinimumStaffing: false, PeacefulPicket: true},
	}
}
