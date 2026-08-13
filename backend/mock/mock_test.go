package mock

import (
	"strings"
	"testing"

	"threadline/contracts"
)

// TestPipelineWiring wires all five pipeline interfaces together through their
// mock implementations to prove the skeleton composes end to end:
//
//	SourceAdapter -> HistoryNormalizer -> ContextExtractor -> ContextValidator -> AOExporter
func TestPipelineWiring(t *testing.T) {
	var (
		src        SourceAdapter
		normalizer HistoryNormalizer
		extractor  ContextExtractor
		validator  ContextValidator
		exporter   AOExporter
	)

	raw, err := src.Convert(nil)
	if err != nil {
		t.Fatalf("SourceAdapter.Convert: %v", err)
	}
	if len(raw) == 0 {
		t.Fatal("SourceAdapter.Convert returned no events")
	}

	events, err := normalizer.Normalize(raw)
	if err != nil {
		t.Fatalf("HistoryNormalizer.Normalize: %v", err)
	}
	if len(events) != len(raw) {
		t.Fatalf("HistoryNormalizer.Normalize returned %d events, want %d", len(events), len(raw))
	}

	ctx, err := extractor.Extract(events)
	if err != nil {
		t.Fatalf("ContextExtractor.Extract: %v", err)
	}
	if len(ctx.Intent) == 0 || len(ctx.BugHistory) == 0 {
		t.Fatalf("ContextExtractor.Extract produced an unexpectedly empty context: %+v", ctx)
	}

	if err := validator.Validate(ctx); err != nil {
		t.Fatalf("ContextValidator.Validate: %v", err)
	}

	artifact, err := exporter.Export(ctx)
	if err != nil {
		t.Fatalf("AOExporter.Export: %v", err)
	}
	if !strings.Contains(artifact, "Threadline AO-ready continuation context") {
		t.Errorf("AOExporter.Export output missing header: %q", artifact)
	}
	if !strings.Contains(artifact, "Bug history") {
		t.Errorf("AOExporter.Export output missing bug history section: %q", artifact)
	}
}

// TestContextValidatorRejectsBadConfidence proves the validator stub actually
// checks confidence values (evidence/confidence/status validation seam).
func TestContextValidatorRejectsBadConfidence(t *testing.T) {
	var validator ContextValidator
	ctx := &contracts.DevelopmentContext{
		Intent: []contracts.ContextItem{{
			ID:         "intent-bad",
			Summary:    "bad",
			Confidence: contracts.ContextConfidence("definitely"),
			Evidence:   []contracts.EvidenceRef{{EventID: "evt-1"}},
			Status:     contracts.ContextStatusActive,
		}},
	}
	if err := validator.Validate(ctx); err == nil {
		t.Fatal("expected validation error for invalid confidence, got nil")
	}
}
