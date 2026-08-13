package context

import "errors"

// ErrUnavailable signals that an AI provider cannot serve a request; callers
// must fall back to heuristic extraction rather than fail the analysis.
var ErrUnavailable = errors.New("provider unavailable")

// Provider is the AI provider abstraction owned by the backend.
// The frontend must never call LLM providers directly; every AI call goes
// through a Provider implementation injected into the extractor.
type Provider interface {
	// Summarize asks the provider to produce a summary snippet.
	// Implementations may return ErrUnavailable to fall back to heuristics.
	Summarize(req SummarizeRequest) (SummarizeResponse, error)
}

type SummarizeRequest struct {
	SessionID string
	Prompt    string
	Context   string // evidence-derived material
}

type SummarizeResponse struct {
	Summary string
}
