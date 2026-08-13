// Package aoexporter defines the AOExporter interface for the final pipeline
// stage: turning a DevelopmentContext into an AO-ready continuation artifact.
//
// Pipeline: Validated Context -> AOExporter -> AO-ready Artifact
//
// The exporter consumes only DevelopmentContext and must not depend on raw
// agent history. The MVP exports an AO-ready continuation prompt / context
// artifact. Direct AO daemon/API integration is out of scope for the MVP.
package aoexporter

import "threadline/contracts"

// AOExporter renders an AO-ready continuation artifact from a
// DevelopmentContext.
type AOExporter interface {
	// Export produces an AO-ready artifact (e.g. a continuation prompt or
	// context document) from the given development context.
	Export(ctx *contracts.DevelopmentContext) (string, error)
}
