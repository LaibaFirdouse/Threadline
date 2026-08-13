package ao

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	contextmodel "threadline/internal/context"
)

// headerInfo is the normalized artifact header shared by the Markdown and JSON
// renderers. Defaults are applied here so both formats are consistent.
type headerInfo struct {
	generatedFor     string
	sourceType       string
	generatedAt      string
	schemaVersion    int
	sourceSessionIDs []string
	repository       *Repository
}

// headerInfo normalizes Options into a concrete header.
func (r renderer) headerInfo() headerInfo {
	o := r.opts

	h := headerInfo{
		generatedFor:     o.GeneratedFor,
		sourceType:       o.SourceType,
		generatedAt:      o.GeneratedAt,
		schemaVersion:    o.SchemaVersion,
		sourceSessionIDs: o.SourceSessionIDs,
		repository:       o.Repository,
	}

	if h.generatedFor == "" {
		if len(o.SourceSessionIDs) == 1 {
			h.generatedFor = "Threadline analysis (session " + o.SourceSessionIDs[0] + ")"
		} else {
			h.generatedFor = "Threadline analysis"
		}
	}
	if h.sourceType == "" {
		h.sourceType = defaultSourceType
	}
	if h.generatedAt == "" {
		h.generatedAt = time.Now().UTC().Format(timestampLayout)
	}
	if h.schemaVersion == 0 {
		h.schemaVersion = defaultSchemaVersion
	}
	return h
}

// sourceJSON mirrors the frozen .threadline/manifest.json source field
// (docs/architecture.md §6.6).
type sourceJSON struct {
	Type string `json:"type"`
}

// headerJSON is the small artifact header: generated-for, source type,
// source session ids, repository identity, timestamp, and schema version.
type headerJSON struct {
	GeneratedFor     string      `json:"generatedFor"`
	Source           sourceJSON  `json:"source"`
	SourceSessionIDs []string    `json:"sourceSessionIds,omitempty"`
	Repository       *Repository `json:"repository,omitempty"`
	GeneratedAt      string      `json:"generatedAt"`
	SchemaVersion    int         `json:"schemaVersion"`
}

// artifactJSON is the wire shape of the JSON export: a small header plus the
// structured DevelopmentContext. The context field serializes with the frozen
// JSON tags from threadline/internal/context so the artifact round-trips.
type artifactJSON struct {
	Header  headerJSON                      `json:"header"`
	Context contextmodel.DevelopmentContext `json:"context"`
}

// renderJSON renders the structured JSON artifact. The output is the
// DevelopmentContext (frozen JSON tags) wrapped in a small header carrying the
// generation metadata.
func (r renderer) renderJSON(ctx context.Context, dc *contextmodel.DevelopmentContext) (string, error) {
	h := r.headerInfo()

	art := artifactJSON{
		Header: headerJSON{
			GeneratedFor:     h.generatedFor,
			Source:           sourceJSON{Type: h.sourceType},
			SourceSessionIDs: h.sourceSessionIDs,
			Repository:       h.repository,
			GeneratedAt:      h.generatedAt,
			SchemaVersion:    h.schemaVersion,
		},
		Context: *dc,
	}

	out, err := json.MarshalIndent(&art, "", "  ")
	if err != nil {
		return "", fmt.Errorf("ao: marshal json artifact: %w", err)
	}
	return string(out), nil
}

// parseArtifactJSON decodes a JSON artifact produced by Export into its header
// and DevelopmentContext parts. Used by callers and tests that consume the
// structured artifact.
func parseArtifactJSON(data []byte) (*artifactJSON, error) {
	var art artifactJSON
	if err := json.Unmarshal(data, &art); err != nil {
		return nil, fmt.Errorf("ao: unmarshal json artifact: %w", err)
	}
	return &art, nil
}
