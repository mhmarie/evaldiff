package eval

import (
	"fmt"
	"io"
)

// WriteText renders the report as an aligned plain-text table.
func WriteText(w io.Writer, r *Report) error {
	if _, err := fmt.Fprintf(w, "base %s -> new %s (threshold %.4f)\n", r.BaseName, r.NextName, r.Threshold); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%-28s %8s %8s %9s  %s\n", "case", "base", "next", "delta", "status"); err != nil {
		return err
	}
	for _, c := range r.Changes {
		if _, err := fmt.Fprintf(w, "%-28s %8.4f %8.4f %+9.4f  %s\n", c.ID, c.Base, c.Next, c.Delta, c.Status); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "regressed=%d improved=%d added=%d removed=%d\n", r.Regressed, r.Improved, r.Added, r.Removed)
	return err
}
