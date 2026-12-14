// card: C4-5, C4-13

package hostadapter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Host records use case-sensitive camelCase and allow unrelated fields.
// The local schema decoder deliberately accepts neither. Avoid struct
// decoding here: it silently folds case and overwrites duplicate counts.
type usageFields map[string]json.RawMessage

func fieldsOf(data []byte) usageFields {
	data = bytes.Trim(data, " \t\r\n")
	if len(data) == 0 || data[0] != '{' {
		return nil
	}
	d := json.NewDecoder(bytes.NewReader(data))
	if _, err := d.Token(); err != nil {
		return nil
	}
	f := usageFields{}
	for d.More() {
		key, err := d.Token()
		name, ok := key.(string)
		if err != nil || !ok || len(name) > 256 || len(f) >= 256 || f[name] != nil {
			return nil
		}
		var raw json.RawMessage
		if d.Decode(&raw) != nil {
			return nil
		}
		f[name] = raw
	}
	end, err := d.Token()
	if err != nil || end != json.Delim('}') || d.InputOffset() != int64(len(data)) {
		return nil
	}
	return f
}

func (f usageFields) text(name string) string {
	var s string
	if raw := f[name]; len(raw) > 1024 || json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}

var usageID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
var usageLabel = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)

func (f usageFields) label(name string) string {
	v := f.text(name)
	if !usageLabel.MatchString(v) {
		return ""
	}
	return v
}

// Only fields in the usage object affect pricing. Never echo new
// field names from the export in diagnostics.
func (f usageFields) hasUnknown(allowed ...string) bool {
	for name := range f {
		if !slices.Contains(allowed, name) {
			return true
		}
	}
	return false
}

func (f usageFields) unknownDimension(split usageFields) bool {
	return f.hasUnknown("input_tokens", "output_tokens", "cache_read_input_tokens", "cache_creation_input_tokens",
		"cache_creation", "server_tool_use", "service_tier", "inference_geo", "speed", "iterations") ||
		split.hasUnknown("ephemeral_5m_input_tokens", "ephemeral_1h_input_tokens")
}

// A valid non-request has no ID. An ungrounded request is unread, never
// charged to a nearby session or assigned the import time.
func parseUsage(line []byte) (Usage, bool) {
	if !utf8.Valid(line) {
		return Usage{}, false
	}
	row := fieldsOf(line)
	if row["usage"] != nil {
		return Usage{}, false
	}
	message := fieldsOf(row["message"])
	switch row.text("type") {
	case "user", "system":
		// A malformed message (including duplicate usage keys) cannot
		// establish that this record is free of charges.
		return Usage{}, (row["message"] == nil || message != nil) && message["usage"] == nil
	case "assistant":
	default:
		return Usage{}, false
	}
	if message.text("model") == "<synthetic>" {
		return Usage{}, true
	}
	u := Usage{SessionID: row.text("sessionId"), RequestID: row.text("requestId"), Model: message.label("model")}
	if _, exists := row["requestId"]; !exists {
		u.RequestID = row.text("uuid")
	}
	at, err := time.Parse(time.RFC3339Nano, row.text("timestamp"))
	if err != nil || at.IsZero() || !usageID.MatchString(u.SessionID) || !usageID.MatchString(u.RequestID) {
		return Usage{}, false
	}
	u.At = at.UTC()
	usage := fieldsOf(message["usage"])
	if usage == nil {
		return Usage{}, false
	}
	reasons := u.readCounts(usage)
	u.checkPriceFields(usage, reasons)
	return u, true
}

// Price KINDS: a total is never substituted for either write bucket.
func (u *Usage) readCounts(f usageFields) []string {
	var reasons []string
	split := fieldsOf(f["cache_creation"])
	if f.unknownDimension(split) {
		reasons = append(reasons, "unknown usage field")
	}
	if f["cache_creation"] != nil && split == nil {
		reasons = append(reasons, "invalid cache_creation")
	}
	u.Counts = make(map[string]int64)
	for _, field := range []struct {
		kind string
		raw  json.RawMessage
	}{
		{"in", f["input_tokens"]}, {"out", f["output_tokens"]}, {"cache_read", f["cache_read_input_tokens"]},
		{"cache_write", split["ephemeral_5m_input_tokens"]}, {"cache_write_1h", split["ephemeral_1h_input_tokens"]},
		{"cache_write_total", f["cache_creation_input_tokens"]},
	} {
		if n, ok := tokenCount(field.raw); ok {
			u.Counts[field.kind] = n
		} else if field.raw != nil {
			reasons = append(reasons, "invalid "+field.kind)
		}
	}
	u.ServerToolCalls = serverCalls(fieldsOf(f["server_tool_use"]))
	return reasons
}

func tokenCount(raw json.RawMessage) (int64, bool) {
	if len(raw) == 0 || len(raw) > 13 {
		return 0, false
	}
	n, err := strconv.ParseInt(string(raw), 10, 64)
	return n, err == nil && n >= 0 && n <= 1_000_000_000_000
}

func serverCalls(f usageFields) int64 {
	if len(f) == 0 {
		return -1
	}
	var sum int64
	for name, raw := range f {
		n, valid := tokenCount(raw)
		if !valid || !strings.HasSuffix(name, "_requests") {
			return -1
		}
		sum += n
	}
	return sum
}

func (u *Usage) writeMismatch() bool {
	total, known := u.Counts["cache_write_total"]
	short, hasShort := u.Counts["cache_write"]
	long, hasLong := u.Counts["cache_write_1h"]
	return known && (short+long > total || hasShort && hasLong && short+long != total)
}

func (u *Usage) checkPriceFields(f usageFields, reasons []string) {
	u.Speed = f.label("speed")
	if _, present := f["speed"]; !present {
		u.Speed = "standard"
	} else if u.Speed == "" {
		reasons = append(reasons, "speed unknown")
	}
	if u.Model == "" {
		reasons = append(reasons, "model unknown")
	}
	if u.ServerToolCalls < 0 {
		reasons = append(reasons, "server_tool_use unknown")
	}
	if u.writeMismatch() {
		reasons = append(reasons, "cache write mismatch")
	}
	reasons = f.neutrality(reasons)
	if reason := iterationProblem(f["iterations"]); reason != "" {
		reasons = append(reasons, reason)
	}
	if reasons != nil {
		u.Incomplete = "incomplete: " + strings.Join(reasons, ", ")
	}
}

// Only known non-neutral values enter a diagnostic, never arbitrary text
// from an import. Unknown price dimensions must still prevent an exact cost.
func (f usageFields) neutrality(reasons []string) []string {
	for _, field := range []struct{ name, neutral, other string }{
		{"service_tier", "standard", "priority"}, {"inference_geo", "global", "us"},
	} {
		switch f.text(field.name) {
		case field.neutral:
			continue
		case field.other:
			reasons = append(reasons, field.name+"="+field.other)
		default:
			reasons = append(reasons, field.name+"=unknown")
		}
	}
	return reasons
}

func iterationProblem(raw json.RawMessage) string {
	var entries []json.RawMessage
	if len(raw) > 65536 || json.Unmarshal(raw, &entries) != nil || entries == nil {
		return "iterations unknown"
	}
	if len(entries) != 1 {
		return fmt.Sprintf("iterations=%d", len(entries))
	}
	entry := fieldsOf(entries[0])
	if entry.hasUnknown("type") {
		return "unknown iteration field"
	}
	if entry.text("type") != "message" {
		return "iterations not a message"
	}
	return ""
}
