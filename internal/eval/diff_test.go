package eval

import (
	"os"
	"path/filepath"
	"testing"
)

func newRun(cases ...CaseResult) *Run {
	return &Run{Name: "run", Cases: cases}
}

func TestCompareStatuses(t *testing.T) {
	base := newRun(
		CaseResult{ID: "a", Score: 0.80},
		CaseResult{ID: "b", Score: 0.50},
		CaseResult{ID: "c", Score: 0.60},
		CaseResult{ID: "d", Score: 0.70},
	)
	next := newRun(
		CaseResult{ID: "a", Score: 0.77},
		CaseResult{ID: "b", Score: 0.53},
		CaseResult{ID: "c", Score: 0.61},
		CaseResult{ID: "e", Score: 0.40},
	)
	tests := []struct {
		name       string
		threshold  float64
		wantStatus map[string]Status
		wantFailed bool
	}{
		{
			name:      "small threshold flags drop",
			threshold: 0.02,
			wantStatus: map[string]Status{
				"a": StatusRegressed,
				"b": StatusImproved,
				"c": StatusUnchanged,
				"d": StatusRemoved,
				"e": StatusAdded,
			},
			wantFailed: true,
		},
		{
			name:      "large threshold hides drop",
			threshold: 0.05,
			wantStatus: map[string]Status{
				"a": StatusUnchanged,
				"b": StatusUnchanged,
				"c": StatusUnchanged,
				"d": StatusRemoved,
				"e": StatusAdded,
			},
			wantFailed: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report, err := Compare(base, next, tc.threshold)
			if err != nil {
				t.Fatalf("compare: %v", err)
			}
			got := make(map[string]Status, len(report.Changes))
			for _, c := range report.Changes {
				got[c.ID] = c.Status
			}
			for id, want := range tc.wantStatus {
				if got[id] != want {
					t.Errorf("case %s status = %q, want %q", id, got[id], want)
				}
			}
			if report.Added != 1 || report.Removed != 1 {
				t.Errorf("added=%d removed=%d, want 1 and 1", report.Added, report.Removed)
			}
			if report.Failed() != tc.wantFailed {
				t.Errorf("failed = %v, want %v", report.Failed(), tc.wantFailed)
			}
		})
	}
}

func TestCompareRejectsNegativeThreshold(t *testing.T) {
	base := newRun(CaseResult{ID: "a", Score: 0.10})
	if _, err := Compare(base, base, -0.01); err == nil {
		t.Fatal("expected error for negative threshold")
	}
}

func TestLoadValidation(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid.json")
	body := `{"name":"base","cases":[{"id":"a","score":0.5,"passed":true}]}`
	if err := os.WriteFile(valid, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	run, err := Load(valid)
	if err != nil {
		t.Fatalf("load valid: %v", err)
	}
	if len(run.Cases) != 1 || run.Cases[0].ID != "a" {
		t.Fatalf("unexpected cases: %+v", run.Cases)
	}
	tests := []struct {
		name string
		body string
	}{
		{"empty cases", `{"name":"x","cases":[]}`},
		{"duplicate id", `{"name":"x","cases":[{"id":"a","score":0.1},{"id":"a","score":0.2}]}`},
		{"score out of range", `{"name":"x","cases":[{"id":"a","score":1.5}]}`},
		{"unknown field", `{"name":"x","cases":[{"id":"a","score":0.1}],"extra":true}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "bad.json")
			if err := os.WriteFile(path, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(path); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
