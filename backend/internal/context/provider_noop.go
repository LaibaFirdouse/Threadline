package context

// NoopProvider is the default Provider implementation. It always reports
// ErrUnavailable, so the extractor falls back to deterministic heuristics and
// never waits on or depends on an AI service.
//
// Integration wiring (main.go) can either leave the extractor's Provider nil
// or install NoopProvider; both produce the same offline behavior. A real
// provider (e.g., an OpenAI-compatible endpoint) implements Provider and
// returns ErrUnavailable when it cannot serve a request.
type NoopProvider struct{}

// Summarize implements Provider.
func (NoopProvider) Summarize(SummarizeRequest) (SummarizeResponse, error) {
	return SummarizeResponse{}, ErrUnavailable
}
