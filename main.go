// Command evaldiff compares two evaluation runs and flags regressions.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/mhmarie/evaldiff/internal/eval"
)

type config struct {
	base      string
	next      string
	threshold float64
	asJSON    bool
	help      bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "evaldiff: %v\n", err)
		fmt.Fprintln(stderr, "usage: evaldiff base.json new.json [--threshold 0.02] [--json]")
		return 2
	}
	if cfg.help {
		fmt.Fprintln(stdout, "usage: evaldiff base.json new.json [--threshold 0.02] [--json]")
		return 0
	}
	base, err := eval.Load(cfg.base)
	if err != nil {
		fmt.Fprintf(stderr, "evaldiff: %v\n", err)
		return 2
	}
	next, err := eval.Load(cfg.next)
	if err != nil {
		fmt.Fprintf(stderr, "evaldiff: %v\n", err)
		return 2
	}
	report, err := eval.Compare(base, next, cfg.threshold)
	if err != nil {
		fmt.Fprintf(stderr, "evaldiff: %v\n", err)
		return 2
	}
	if cfg.asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			fmt.Fprintf(stderr, "evaldiff: %v\n", err)
			return 2
		}
	} else if err := eval.WriteText(stdout, report); err != nil {
		fmt.Fprintf(stderr, "evaldiff: %v\n", err)
		return 2
	}
	if report.Failed() {
		return 1
	}
	return 0
}

func parseArgs(args []string) (config, error) {
	cfg := config{}
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			cfg.help = true
		case arg == "--json":
			cfg.asJSON = true
		case arg == "--threshold":
			if i+1 >= len(args) {
				return cfg, fmt.Errorf("--threshold needs a value")
			}
			i++
			value, err := strconv.ParseFloat(args[i], 64)
			if err != nil {
				return cfg, fmt.Errorf("invalid threshold %q", args[i])
			}
			cfg.threshold = value
		case strings.HasPrefix(arg, "--threshold="):
			value, err := strconv.ParseFloat(strings.TrimPrefix(arg, "--threshold="), 64)
			if err != nil {
				return cfg, fmt.Errorf("invalid threshold %q", arg)
			}
			cfg.threshold = value
		case strings.HasPrefix(arg, "-"):
			return cfg, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if cfg.help {
		return cfg, nil
	}
	if len(positional) != 2 {
		return cfg, fmt.Errorf("expected base and new run files, got %d", len(positional))
	}
	if cfg.threshold < 0 {
		return cfg, fmt.Errorf("threshold must not be negative")
	}
	cfg.base = positional[0]
	cfg.next = positional[1]
	return cfg, nil
}
