package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

// keyList collects repeated --key flags in the order they appear.
type keyList []string

func (k *keyList) String() string { return strings.Join(*k, ",") }

func (k *keyList) Set(value string) error {
	if value == "" {
		return fmt.Errorf("key must not be empty")
	}
	*k = append(*k, value)
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "rlimit:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("rlimit", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	rate := fs.Float64("rate", 5, "tokens added per second")
	burst := fs.Int("burst", 10, "bucket capacity per key")
	cost := fs.Float64("cost", 1, "tokens consumed per request")
	asJSON := fs.Bool("json", false, "print per key counters as JSON")
	var keys keyList
	fs.Var(&keys, "key", "key to charge, repeatable")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if len(keys) == 0 {
		return fmt.Errorf("at least one --key is required")
	}

	limiter, err := New(Config{Rate: *rate, Burst: *burst})
	if err != nil {
		return err
	}

	for _, key := range keys {
		status := "allow"
		if !limiter.Allow(key, *cost) {
			status = "reject"
		}
		fmt.Printf("%s %s\n", key, status)
	}

	if !*asJSON {
		return nil
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(limiter.Snapshot())
}
