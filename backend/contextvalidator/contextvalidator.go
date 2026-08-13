// Package contextvalidator defines the ContextValidator interface for the
// evidence validation pipeline stage.
//
// Pipeline: DevelopmentContext -> ContextValidator -> Validated Context
//
// Validation checks evidence references, confidence, and status of every
// context item so downstream stages only ever see well-formed context.
package contextvalidator

import "threadline/contracts"

// ContextValidator validates a DevelopmentContext.
type ContextValidator interface {
	// Validate returns an error describing any problem found with evidence
	// references, confidence values, or status values in the context.
	Validate(ctx *contracts.DevelopmentContext) error
}
