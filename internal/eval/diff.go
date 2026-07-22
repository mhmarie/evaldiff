// Package eval loads evaluation runs and compares them case by case.
package eval

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
)

// CaseResult is one scored case inside a run.
type CaseResult struct {
	ID     string  `json:"id"`
	Score  float64 `json:"score"`
	Passed bool    `json:"passed"`
}

// Run is a single evaluation output file.
type Run struct {
	Name  string       `json:"name"`
	Model string       `json:"model"`
	Cases []CaseResult `json:"cases"`
}

// Status classifies how a case moved between runs.
type Status string

const (
	StatusRegressed Status = "regressed"
	StatusImproved  Status = "improved"
	StatusUnchanged Status = "unchanged"
	StatusAdded     Status = "added"
	StatusRemoved   Status = "removed"
)

// Change is the comparison outcome for one case.
type Change struct {
	ID     string  `json:"id"`
	Status Status  `json:"status"`
	Base   float64 `json:"base"`
	Next   float64 `json:"next"`
	Delta  float64 `json:"delta"`
}

// Report holds every change plus the totals used by the CLI.
type Report struct {
	Threshold float64  `json:"threshold"`
	BaseName  string   `json:"base_name"`
	NextName  string   `json:"next_name"`
	Changes   []Change `json:"changes"`
	Regressed int      `json:"regressed"`
	Improved  int      `json:"improved"`
	Added     int      `json:"added"`
	Removed   int      `json:"removed"`
}

// Load reads and validates one run file.
func Load(path string) (*Run, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var run Run
	if err := dec.Decode(&run); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	if err := run.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &run, nil
}

func (r *Run) validate() error {
	if len(r.Cases) == 0 {
		return errors.New("run has no cases")
	}
	seen := make(map[string]bool, len(r.Cases))
	for i, c := range r.Cases {
		if c.ID == "" {
			return fmt.Errorf("case %d has empty id", i)
		}
		if seen[c.ID] {
			return fmt.Errorf("duplicate case id %q", c.ID)
		}
		seen[c.ID] = true
		if c.Score < 0 || c.Score > 1 {
			return fmt.Errorf("case %q score %v outside [0,1]", c.ID, c.Score)
		}
	}
	return nil
}

// Compare pairs cases by id and classifies each delta against threshold.
func Compare(base, next *Run, threshold float64) (*Report, error) {
	if base == nil || next == nil {
		return nil, errors.New("both runs are required")
	}
	if threshold < 0 {
		return nil, errors.New("threshold must not be negative")
	}
	nextByID := make(map[string]CaseResult, len(next.Cases))
	for _, c := range next.Cases {
		nextByID[c.ID] = c
	}
	report := &Report{Threshold: threshold, BaseName: base.Name, NextName: next.Name}
	seen := make(map[string]bool, len(base.Cases))
	for _, c := range base.Cases {
		seen[c.ID] = true
		other, ok := nextByID[c.ID]
		if !ok {
			report.Removed++
			report.Changes = append(report.Changes, Change{ID: c.ID, Status: StatusRemoved, Base: c.Score, Delta: -c.Score})
			continue
		}
		report.Changes = append(report.Changes, classify(c, other, threshold))
	}
	added := make([]Change, 0)
	for _, c := range next.Cases {
		if seen[c.ID] {
			continue
		}
		added = append(added, Change{ID: c.ID, Status: StatusAdded, Next: c.Score, Delta: c.Score})
	}
	sort.Slice(added, func(i, j int) bool { return added[i].ID < added[j].ID })
	report.Changes = append(report.Changes, added...)
	report.Added = len(added)
	for _, ch := range report.Changes {
		switch ch.Status {
		case StatusRegressed:
			report.Regressed++
		case StatusImproved:
			report.Improved++
		}
	}
	return report, nil
}

func classify(base, next CaseResult, threshold float64) Change {
	delta := next.Score - base.Score
	change := Change{ID: base.ID, Base: base.Score, Next: next.Score, Delta: delta}
	switch {
	case delta < 0 && -delta >= threshold:
		change.Status = StatusRegressed
	case delta > 0 && delta >= threshold:
		change.Status = StatusImproved
	default:
		change.Status = StatusUnchanged
	}
	return change
}

// Failed reports whether any case regressed past the threshold.
func (r *Report) Failed() bool { return r.Regressed > 0 }
