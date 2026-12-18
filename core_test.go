package main

import (
	"strings"
	"testing"
)

func TestEssentialClassificationAndNotice(t *testing.T) {
	r, err := Explain(Scenario{Activity: "hospital_health", NoticeDate: "2026-12-15", PlannedStart: "2026-12-17",
		AssemblyApproved: true, NegotiationAttempted: true, EmployerNotified: true,
		PublicNotified: true, MinimumStaffing: true, PeacefulPicket: true})
	if err != nil {
		t.Fatal(err)
	}
	if !r.Essential || r.Category != "essential" || r.RequiredNoticeHours != 72 {
		t.Fatalf("essential classification wrong: %+v", r)
	}
	if r.NoticeHours != 48 || r.NoticeOK || r.EarliestStart != "2026-12-18" || r.Verdict != "not_ready" {
		t.Fatalf("short notice for essential service must fail: %+v", r)
	}
}

func TestStandardNotice48h(t *testing.T) {
	r, err := Explain(Scenario{Activity: "retail", NoticeDate: "2026-12-16", PlannedStart: "2026-12-18",
		AssemblyApproved: true, NegotiationAttempted: true, EmployerNotified: true,
		PublicNotified: true, MinimumStaffing: true, PeacefulPicket: true})
	if err != nil {
		t.Fatal(err)
	}
	if r.Essential || r.RequiredNoticeHours != 48 || !r.NoticeOK || r.Verdict != "ready" || r.ScorePercent != 100 {
		t.Fatalf("standard 48h notice should be ready: %+v", r)
	}
}

func TestSensitiveCategory(t *testing.T) {
	r, err := Explain(Scenario{Activity: "education", NoticeDate: "2026-12-15", PlannedStart: "2026-12-18",
		AssemblyApproved: true, NegotiationAttempted: true, EmployerNotified: true,
		PublicNotified: false, MinimumStaffing: true, PeacefulPicket: true})
	if err != nil {
		t.Fatal(err)
	}
	if r.Category != "sensitive" || r.Essential || r.RequiredNoticeHours != 48 {
		t.Fatalf("education should be sensitive, 48h: %+v", r)
	}
	for _, c := range r.Checklist {
		if c.Code == "public_notice" && c.Status != "warn" {
			t.Fatalf("sensitive without public notice should warn, got %s", c.Status)
		}
	}
	if r.Verdict != "almost_ready" {
		t.Fatalf("only a warning => almost_ready, got %s", r.Verdict)
	}
}

func TestDemoVerdictsAndTimeline(t *testing.T) {
	reports, err := ExplainAll(DemoScenarios())
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"not_ready", "ready", "almost_ready"}
	for i, w := range want {
		if reports[i].Verdict != w {
			t.Fatalf("demo[%d] verdict %s, want %s", i, reports[i].Verdict, w)
		}
		if len(reports[i].Checklist) != 7 || len(reports[i].Timeline) != 3 {
			t.Fatalf("demo[%d] checklist/timeline incomplete", i)
		}
	}
	// hospital: public notice missing is the blocker, earliest = notice+72h
	if reports[0].EarliestStart != "2026-12-18" || reports[0].NoticeHours != 96 {
		t.Fatalf("hospital timeline wrong: %+v", reports[0])
	}
	if reports[1].ScorePercent != 100 {
		t.Fatalf("transport should score 100, got %d", reports[1].ScorePercent)
	}
}

func TestValidationErrors(t *testing.T) {
	if _, err := Explain(Scenario{Activity: "moon_base", NoticeDate: "2026-12-15", PlannedStart: "2026-12-19"}); err == nil {
		t.Fatal("unknown activity should error")
	}
	if _, err := Explain(Scenario{Activity: "retail", NoticeDate: "15/12/2026", PlannedStart: "2026-12-19"}); err == nil {
		t.Fatal("bad date format should error")
	}
	if _, err := Explain(Scenario{Activity: "retail", NoticeDate: "2026-12-19", PlannedStart: "2026-12-15"}); err == nil {
		t.Fatal("planned before notice should error")
	}
	if _, err := ExplainAll(nil); err == nil {
		t.Fatal("empty scenario list should error")
	}
}

func TestDutiesByCategory(t *testing.T) {
	essential, _ := Explain(DemoScenarios()[1])
	joined := strings.Join(essential.Duties, ",")
	if !strings.Contains(joined, "minimum_service") || !strings.Contains(joined, "notify_public") {
		t.Fatalf("essential duties missing: %s", joined)
	}
	standard, _ := Explain(DemoScenarios()[2])
	if strings.Contains(strings.Join(standard.Duties, ","), "minimum_service") {
		t.Fatal("standard activity should not carry minimum_service duty")
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoScenarios()), ChartSVG(DemoScenarios())
	if a != b || !strings.Contains(a, "public_transport") || !strings.Contains(a, "not legal advice") {
		t.Fatal("chart must be deterministic and carry the disclaimer")
	}
}
