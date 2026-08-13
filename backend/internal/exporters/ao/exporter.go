// Package ao renders AO-ready continuation artifacts from a validated
// DevelopmentContext.
//
// The exporter consumes ONLY DevelopmentContext (threadline/internal/context):
// it never reads raw history, never touches OpenCode internals, and knows
// nothing about the AO daemon. Raw agent history is evidence, not product —
// artifacts contain only summaries and evidence references (canonical event
// ids), so a fresh agent session can continue the work from the artifact alone.
//
// # API route
//
// The HTTP handler for POST /api/sessions/:id/export/ao is owned by
// backend/internal/api (contract frozen in docs/workers/backend.md §5). The
// handler constructs an exporter with New (optionally passing header metadata
// such as the analyzed repository identity) and calls Export(ctx, dc, format).
// The returned string is the exact artifact content: the backend returns it in
// the response and the frontend copies it to the clipboard or saves it to a
// file. The exporter never writes files.
//
// Request: {"format": "clipboard|markdown|json"}. Response:
// {"sessionId": "...", "format": "...", "artifact": "<content>"}.
// Clipboard and Markdown formats return identical content; the frontend owns
// the actual clipboard write.
package ao

import (
	"context"
	"errors"
	"fmt"

	// Imported as contextmodel because the stdlib "context" package is already
	// in scope; the frozen signature is
	// Export(ctx context.Context, dc *context.DevelopmentContext, format Format).
	contextmodel "threadline/internal/context"
)

// Format selects the AO-ready artifact rendering.
type Format string

const (
	// FormatClipboard is content ready to copy to the clipboard (identical to
	// FormatMarkdown; the frontend performs the actual clipboard write).
	FormatClipboard Format = "clipboard"
	// FormatMarkdown is the Markdown continuation artifact.
	FormatMarkdown Format = "markdown"
	// FormatJSON is the structured DevelopmentContext JSON artifact.
	FormatJSON Format = "json"
)

// Exporter consumes ONLY DevelopmentContext and renders an AO-ready artifact.
// It must never access raw history or AO internals.
//
// This interface is frozen in docs/workers/backend.md §5; do not change its
// method signature.
type Exporter interface {
	// Export renders the artifact. The returned string is the exact content to
	// copy to the clipboard or save to a file.
	Export(ctx context.Context, dc *contextmodel.DevelopmentContext, format Format) (string, error)
}

// Repository identifies the repository the analyzed session belongs to. It
// mirrors the .threadline/manifest.json repository field (docs/architecture.md
// §6.6) so callers can map discovery.Repository values through directly.
type Repository struct {
	Path     string `json:"path,omitempty"`
	Worktree string `json:"worktree,omitempty"`
	VCS      string `json:"vcs,omitempty"`
	Head     string `json:"head,omitempty"`
}

// Options configures the artifact header. Every field is optional; unset
// fields fall back to the defaults documented on each field.
type Options struct {
	// GeneratedFor is a short label identifying what the artifact was generated
	// for (for example the analyzed repository path or session title). It makes
	// the artifact self-contained for a fresh agent session. Defaults to
	// "Threadline analysis" (with the primary source session id when known).
	GeneratedFor string
	// SourceType identifies the source system the events came from. Defaults to
	// "opencode" (the only MVP source).
	SourceType string
	// SourceSessionIDs lists the source session ids that were analyzed.
	SourceSessionIDs []string
	// Repository identifies the analyzed repository, if known.
	Repository *Repository
	// GeneratedAt is the artifact generation timestamp in ISO-8601 UTC. Defaults
	// to the current time at export time.
	GeneratedAt string
	// SchemaVersion is the Threadline schema version of the artifact. Defaults
	// to 1 (the MVP schema version).
	SchemaVersion int
}

const (
	defaultSourceType    = "opencode"
	defaultSchemaVersion = 1
	// timestampLayout formats an ISO-8601 timestamp with milliseconds in UTC.
	timestampLayout = "2006-01-02T15:04:05.000Z07:00"
)

// Option configures an exporter at construction time.
type Option func(*Options)

// WithGeneratedFor sets the artifact header's GeneratedFor label.
func WithGeneratedFor(label string) Option {
	return func(o *Options) { o.GeneratedFor = label }
}

// WithSourceType sets the artifact header's SourceType. Defaults to "opencode".
func WithSourceType(t string) Option {
	return func(o *Options) { o.SourceType = t }
}

// WithSourceSessionIDs sets the source session ids recorded in the header.
func WithSourceSessionIDs(ids []string) Option {
	return func(o *Options) { o.SourceSessionIDs = ids }
}

// WithRepository sets the repository identity recorded in the header.
func WithRepository(r Repository) Option {
	return func(o *Options) { o.Repository = &r }
}

// WithGeneratedAt sets the artifact generation timestamp (ISO-8601 UTC).
// Defaults to the current time at export time.
func WithGeneratedAt(t string) Option {
	return func(o *Options) { o.GeneratedAt = t }
}

// WithSchemaVersion sets the artifact schema version. Defaults to 1.
func WithSchemaVersion(v int) Option {
	return func(o *Options) { o.SchemaVersion = v }
}

// ErrUnknownFormat is returned by Export when format is neither clipboard,
// markdown, nor json.
var ErrUnknownFormat = errors.New("ao: unknown export format")

// ErrNilContext is returned by Export when the DevelopmentContext is nil.
var ErrNilContext = errors.New("ao: nil DevelopmentContext")

// renderer is the concrete Exporter implementation.
type renderer struct {
	opts Options
}

// New returns an Exporter that renders AO-ready artifacts from a validated
// DevelopmentContext. Options configure the artifact header (generated-for
// label, source type, repository identity, timestamp, schema version); all are
// optional.
func New(opts ...Option) Exporter {
	o := Options{
		SourceType:    defaultSourceType,
		SchemaVersion: defaultSchemaVersion,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	return renderer{opts: o}
}

// Export renders the artifact for the requested format.
func (r renderer) Export(ctx context.Context, dc *contextmodel.DevelopmentContext, format Format) (string, error) {
	if dc == nil {
		return "", ErrNilContext
	}
	switch format {
	case FormatClipboard, FormatMarkdown:
		// The clipboard artifact is the Markdown artifact; the frontend
		// performs the actual clipboard write (docs/workers/ao-exporter.md).
		return r.renderMarkdown(ctx, dc), nil
	case FormatJSON:
		return r.renderJSON(ctx, dc)
	default:
		return "", fmt.Errorf("%w: %q", ErrUnknownFormat, format)
	}
}
