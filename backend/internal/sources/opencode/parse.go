package opencode

import (
	"bytes"
	"encoding/json"
	"time"

	"threadline/internal/history"
)

// isoLayout renders timestamps as ISO-8601 with millisecond precision, UTC.
const isoLayout = "2006-01-02T15:04:05.000Z07:00"

// isoTime converts a millisecond Unix epoch to ISO-8601 with ms (UTC).
func isoTime(ms int64) string {
	return time.UnixMilli(ms).UTC().Format(isoLayout)
}

// decodeJSON decodes raw JSON into dst with json.Number for numbers so the
// adapter round-trips values (timestamps, costs, counts) verbatim.
func decodeJSON(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return dec.Decode(dst)
}

// messageData is the subset of message.data the adapter reads.
type messageData struct {
	Role    string          `json:"role"`
	Time    *messageTime    `json:"time"`
	Agent   string          `json:"agent"`
	Model   map[string]any  `json:"model"`
	Summary json.RawMessage `json:"summary"`
}

type messageTime struct {
	Created int64 `json:"created"`
}

// partData is the subset of part.data the adapter reads. The type field is
// the discriminator (§8.3); the remaining fields are type-specific.
type partData struct {
	Type     string          `json:"type"`
	Text     string          `json:"text"`
	Time     *partTime       `json:"time"`
	Tool     string          `json:"tool"`
	CallID   string          `json:"callID"`
	State    json.RawMessage `json:"state"`
	Hash     string          `json:"hash"`
	Files    []string        `json:"files"`
	Snapshot string          `json:"snapshot"`
	Reason   string          `json:"reason"`
	Tokens   json.RawMessage `json:"tokens"`
	Cost     json.RawMessage `json:"cost"`
	Auto     *bool           `json:"auto"`
	Overflow *bool           `json:"overflow"`
}

type partTime struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"`
}

// eventFromPart maps one part row to its canonical event per
// docs/architecture.md §8.5. The returned skipped flag is true when the part
// type is unrecognized or the payload is malformed; skipped rows never become
// events. When skipped, skipType holds the part type discriminator (or the
// reason for malformed payloads).
func eventFromPart(p partRow) (ev history.HistoryEvent, skipped bool, skipType string) {
	base := history.HistoryEvent{
		ID:        p.ID,
		SessionID: p.SessionID,
		Timestamp: isoTime(p.TimeCreated),
		Source:    history.SourceOpenCode,
	}
	var d partData
	if err := decodeJSON(p.Data, &d); err != nil {
		return history.HistoryEvent{}, true, "malformed part JSON: " + err.Error()
	}
	switch d.Type {
	case "text":
		actor := history.ActorAgent
		if p.ParentRole == "user" {
			actor = history.ActorUser
		}
		base.Actor = actor
		base.Type = history.EventMessage
		base.Content = d.Text
		base.Metadata = map[string]any{}
		return base, false, ""
	case "reasoning":
		base.Actor = history.ActorAgent
		base.Type = history.EventReasoning
		base.Content = d.Text
		meta := map[string]any{}
		if d.Time != nil {
			meta["startMs"] = d.Time.Start
			meta["endMs"] = d.Time.End
		}
		base.Metadata = meta
		return base, false, ""
	case "tool":
		return eventFromTool(base, d), false, ""
	case "patch":
		base.Actor = history.ActorAgent
		base.Type = history.EventFileChange
		meta := map[string]any{}
		if d.Hash != "" {
			meta["hash"] = d.Hash
		}
		if d.Files != nil {
			meta["files"] = d.Files
		}
		base.Metadata = meta
		return base, false, ""
	case "step-start":
		base.Actor = history.ActorSystem
		base.Type = history.EventSession
		meta := map[string]any{"kind": "step-start"}
		if d.Snapshot != "" {
			meta["snapshot"] = d.Snapshot
		}
		base.Metadata = meta
		return base, false, ""
	case "step-finish":
		base.Actor = history.ActorSystem
		base.Type = history.EventSession
		meta := map[string]any{"kind": "step-finish", "reason": d.Reason}
		if len(d.Tokens) > 0 {
			var tokens map[string]any
			if err := decodeJSON(d.Tokens, &tokens); err == nil {
				meta["tokens"] = tokens
			}
		}
		if len(d.Cost) > 0 {
			var cost any
			if err := decodeJSON(d.Cost, &cost); err == nil {
				meta["cost"] = cost
			}
		}
		base.Metadata = meta
		return base, false, ""
	case "compaction":
		base.Actor = history.ActorSystem
		base.Type = history.EventSession
		meta := map[string]any{"kind": "compaction"}
		if d.Auto != nil {
			meta["auto"] = *d.Auto
		}
		if d.Overflow != nil {
			meta["overflow"] = *d.Overflow
		}
		base.Metadata = meta
		return base, false, ""
	default:
		// Unrecognized part types are logged and skipped — never fabricated
		// into events (§8.5).
		return history.HistoryEvent{}, true, d.Type
	}
}

// eventFromTool maps a tool part to either a tool_call event (status
// completed/running/pending) or an error event (status error) (§8.5).
func eventFromTool(base history.HistoryEvent, d partData) history.HistoryEvent {
	state := map[string]any{}
	if len(d.State) > 0 {
		_ = decodeJSON(d.State, &state)
	}
	status, _ := state["status"].(string)
	if status == "error" {
		content, _ := state["error"].(string)
		if content == "" {
			content = "tool failed: " + d.Tool
		}
		meta := map[string]any{
			"tool":   d.Tool,
			"callID": d.CallID,
		}
		if input, ok := state["input"]; ok {
			meta["input"] = input
		}
		base.Actor = history.ActorTool
		base.Type = history.EventError
		base.Content = content
		base.Metadata = meta
		return base
	}
	// completed / running / pending -> tool_call. content = state.output
	// ("" if absent).
	output, _ := state["output"].(string)
	base.Actor = history.ActorTool
	base.Type = history.EventToolCall
	base.Content = output
	base.Metadata = map[string]any{
		"tool":   d.Tool,
		"callID": d.CallID,
		"state":  state,
	}
	return base
}

// eventFromUserMessage maps a user message with no text parts to the §8.5
// fallback event (empty content). Malformed payloads are skipped, not
// fabricated.
func eventFromUserMessage(m userMessageRow) (ev history.HistoryEvent, skipped bool, reason string) {
	var d messageData
	if err := decodeJSON(m.Data, &d); err != nil {
		return history.HistoryEvent{}, true, "malformed message JSON: " + err.Error()
	}
	meta := map[string]any{"kind": "user_message"}
	if len(d.Summary) > 0 {
		var summary map[string]any
		if err := decodeJSON(d.Summary, &summary); err == nil {
			meta["summary"] = summary
		}
	}
	return history.HistoryEvent{
		ID:        m.ID,
		SessionID: m.SessionID,
		Timestamp: isoTime(m.TimeCreated),
		Source:    history.SourceOpenCode,
		Actor:     history.ActorUser,
		Type:      history.EventMessage,
		Metadata:  meta,
	}, false, ""
}
