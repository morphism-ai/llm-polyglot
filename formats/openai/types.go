package openai

import "encoding/json"

// ============================================================================
// OpenAI Formats Shared Types
// ============================================================================

// ReasoningEffort constrains reasoning effort for reasoning models.
// Not all reasoning models support every value.
type ReasoningEffort string

const (
	ReasoningEffortNone    ReasoningEffort = "none"    // disable reasoning entirely
	ReasoningEffortMinimal ReasoningEffort = "minimal" // minimal internal thinking
	ReasoningEffortLow     ReasoningEffort = "low"     // light reasoning, lower latency/cost
	ReasoningEffortMedium  ReasoningEffort = "medium"  // balanced effort (common default)
	ReasoningEffortHigh    ReasoningEffort = "high"    // deep reasoning for hard tasks
	ReasoningEffortXHigh   ReasoningEffort = "xhigh"   // extra-high effort (newer models)
	ReasoningEffortMax     ReasoningEffort = "max"     // maximum available effort
)

// ServiceTier is the processing tier used to serve a request.
// The response reports the tier actually used, which may differ from the requested value.
type ServiceTier string

const (
	ServiceTierAuto     ServiceTier = "auto"     // use project-configured tier (default)
	ServiceTierDefault  ServiceTier = "default"  // standard pricing and performance
	ServiceTierFlex     ServiceTier = "flex"     // lower cost, higher latency
	ServiceTierScale    ServiceTier = "scale"    // reserved Scale Tier capacity
	ServiceTierPriority ServiceTier = "priority" // premium low-latency processing
)

// Verbosity constrains the verbosity of the model's response.
type Verbosity string

const (
	VerbosityLow    Verbosity = "low"    // concise, shorter answers
	VerbosityMedium Verbosity = "medium" // balanced detail (default)
	VerbosityHigh   Verbosity = "high"   // more detailed, longer answers
)

// FunctionDefinition describes a callable function.
type FunctionDefinition struct {
	Name        string          `json:"name"`                  // identifier used when calling
	Description string          `json:"description,omitempty"` // human-readable summary
	Parameters  json.RawMessage `json:"parameters,omitempty"`  // JSON schema for parameters
	Strict      *bool           `json:"strict,omitempty"`      // strict schema adherence
}

// CustomToolInputFormat represents the input format for a custom tool.
//
// Type values:
//
//	"text"    - unconstrained free-form text;
//	"grammar" - a user-defined grammar.
type CustomToolInputFormat struct {
	Type string `json:"type"` // "text" | "grammar"

	// Present when Type == "grammar"
	Grammar *Grammar `json:"grammar,omitempty"`
}

// Grammar defines the user-specified grammar and its syntax.
type Grammar struct {
	Definition string `json:"definition"` // grammar definition text
	Syntax     string `json:"syntax"`     // "lark" | "regex"
}

// ResponseFormat constrains the output shape.
//
// Type values:
//
//	"text"        - free-form text
//	"json_object" - a JSON object
//	"json_schema" - a JSON schema-constrained object
//	"grammar"     - a custom grammar-constrained text
//	"python"      - valid Python code
type ResponseFormat struct {
	Type string `json:"type"` // "text" | "json_object" | "json_schema" | "grammar" | "python"

	// Present when Type == "json_schema"
	JSONSchema *JSONSchema `json:"json_schema,omitempty"` // schema

	// Present when Type == "grammar"
	Grammar string `json:"grammar,omitempty"` // custom grammar
}

// JSONSchema describes a structured output schema.
type JSONSchema struct {
	Name        string          `json:"name"`                  // schema identifier
	Description string          `json:"description,omitempty"` // summary of the response format
	Schema      json.RawMessage `json:"schema"`                // JSON schema
	Strict      *bool           `json:"strict,omitempty"`      // strict schema adherence
}
