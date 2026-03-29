package adapter

import (
	"encoding/json"
	"strings"
)

func ExtractText(raw json.RawMessage) string {
	if len(raw) == 0 { return "" }
	var s string
	if err := json.Unmarshal(raw, &s); err == nil { return s }
	var blocks []struct{ Type, Text string }
	if err := json.Unmarshal(raw, &blocks); err == nil {
		parts := []string{}
		for _, b := range blocks {
			if (b.Type == "text" || b.Type == "output_text") && b.Text != "" { parts = append(parts, b.Text) }
		}
		return strings.Join(parts, "\n")
	}
	return ""
}
