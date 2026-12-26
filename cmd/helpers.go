package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// writePrettyJSON pretty-prints raw JSON to stdout, falling back to raw output
// if indentation fails. Used by --raw across all subcommands.
func writePrettyJSON(raw []byte) error {
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, raw, "", "  "); err != nil {
		_, _ = os.Stdout.Write(raw)
		fmt.Fprintln(os.Stdout)
		return nil
	}
	_, _ = os.Stdout.Write(pretty.Bytes())
	fmt.Fprintln(os.Stdout)
	return nil
}

func encodeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// joinFilters joins multiple OData filter clauses with " and ", skipping empty.
func joinFilters(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " and ")
}

// shortDate returns YYYY-MM-DD from a full ODA timestamp like "2024-09-15T13:45:00".
func shortDate(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}
