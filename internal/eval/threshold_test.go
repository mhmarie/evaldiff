package eval

import "testing"

func TestZeroThresholdFlagsAnyDrop(t *testing.T) {
	tests := []struct {
		name     string
		base     float64
		next     float64
		wantFail bool
	}{
		{"tiny drop", 0.5000, 0.4999, true},
		{"flat score", 0.5000, 0.5000, false},
		{"rise only", 0.4000, 0.4001, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			base := &Run{Name: "base", Cases: []CaseResult{{ID: "a", Score: tc.base}}}
			next := &Run{Name: "next", Cases: []CaseResult{{ID: "a", Score: tc.next}}}
			report, err := Compare(base, next, 0)
			if err != nil {
				t.Fatalf("compare: %v", err)
			}
			if report.Failed() != tc.wantFail {
				t.Fatalf("failed = %v, want %v", report.Failed(), tc.wantFail)
			}
		})
	}
}
