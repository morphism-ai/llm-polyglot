package chat

import (
	"encoding/json"

	. "github.com/morphism-ai/llm-polyglot/formats/openai"
)

// ============================================================================
// Chat Completions Format Request Types
// ============================================================================

// Request is the body of POST /v1/chat/completions.
type Request struct {
	Messages             []MessageParam      `json:"messages"`                         // A list of messages comprising the conversation so far. minItems: 1.
	Model                string              `json:"model"`                            // Model ID used to generate the response, like "gpt-4o" or "o3".
	Audio                *AudioParam         `json:"audio,omitempty"`                  // Audio output params. Required when modalities includes "audio".
	FrequencyPenalty     *float64            `json:"frequency_penalty,omitempty"`      // -2.0 to 2.0; penalize frequent tokens.
	FunctionCall         *FunctionCall       `json:"function_call,omitempty"`          // Deprecated: use tool_choice.
	Functions            []Function          `json:"functions,omitempty"`              // Deprecated: use tools.
	LogitBias            map[string]int      `json:"logit_bias,omitempty"`             // Map token IDs to bias values -100 to 100.
	Logprobs             *bool               `json:"logprobs,omitempty"`               // Return log probabilities of output tokens. Default false.
	MaxCompletionTokens  *int64              `json:"max_completion_tokens,omitempty"`  // Upper bound for tokens generated, including reasoning.
	MaxTokens            *int64              `json:"max_tokens,omitempty"`             // Deprecated: use max_completion_tokens.
	Metadata             map[string]string   `json:"metadata,omitempty"`               // Key-value pairs (max 16) attached to the request.
	Modalities           []string            `json:"modalities,omitempty"`             // Output modalities: "text"(default), "audio".
	Moderation           *ModerationConfig   `json:"moderation,omitempty"`             // Moderation configuration.
	N                    *int64              `json:"n,omitempty"`                      // How many choices to generate. 1–128. Default 1.
	ParallelToolCalls    *bool               `json:"parallel_tool_calls,omitempty"`    // Whether to allow parallel tool calls. Default true.
	Prediction           *Prediction         `json:"prediction,omitempty"`             // Predicted Output configuration.
	PresencePenalty      *float64            `json:"presence_penalty,omitempty"`       // -2.0 to 2.0; penalize present tokens.
	PromptCacheKey       string              `json:"prompt_cache_key,omitempty"`       // Cache key for similar requests. Replaces "user".
	PromptCacheOptions   *PromptCacheOptions `json:"prompt_cache_options,omitempty"`   // Prompt cache configuration.
	PromptCacheRetention string              `json:"prompt_cache_retention,omitempty"` // Deprecated: use prompt_cache_options.ttl. "in_memory" | "24h".
	ReasoningEffort      ReasoningEffort     `json:"reasoning_effort,omitempty"`       // gpt-5/o-series only. none|minimal|low|medium|high|xhigh|max.
	ResponseFormat       *ResponseFormat     `json:"response_format,omitempty"`        // Output format: text | json_object | json_schema.
	SafetyIdentifier     string              `json:"safety_identifier,omitempty"`      // Stable identifier for abuse detection. maxLength 64.
	Seed                 *int64              `json:"seed,omitempty"`                   // Deprecated: best-effort deterministic sampling.
	ServiceTier          ServiceTier         `json:"service_tier,omitempty"`           // "auto" | "default" | "flex" | "scale" | "priority".
	Stop                 *StopOrList         `json:"stop,omitempty"`                   // Up to 4 sequences where the API will stop generating.
	Store                *bool               `json:"store,omitempty"`                  // Store output for distillation/evals. Default false.
	Stream               *bool               `json:"stream,omitempty"`                 // Stream partial deltas via SSE. Default false.
	StreamOptions        *StreamOptions      `json:"stream_options,omitempty"`         // Stream options, e.g. include_usage.
	Temperature          *float64            `json:"temperature,omitempty"`            // Sampling temperature 0–2. Default 1.
	ToolChoice           *ToolChoice         `json:"tool_choice,omitempty"`            // "none" | "auto" | "required" | {"type":"function","function":{"name":...}} | {"type":"custom",...} | {"type":"allowed_tools",...}.
	Tools                []Tool              `json:"tools,omitempty"`                  // A list of tools the model may call.
	TopLogprobs          *int64              `json:"top_logprobs,omitempty"`           // 0–20: max top tokens at each position. Requires logprobs=true.
	TopP                 *float64            `json:"top_p,omitempty"`                  // Nucleus sampling. Default 1.
	User                 string              `json:"user,omitempty"`                   // Deprecated: use safety_identifier and prompt_cache_key.
	Verbosity            Verbosity           `json:"verbosity,omitempty"`              // Output verbosity: "low" | "medium" | "high".
	WebSearchOptions     *WebSearchOptions   `json:"web_search_options,omitempty"`     // Web search tool configuration.
}

// AudioParam configures audio output. Required when modalities includes
// "audio".
type AudioParam struct {
	Voice  Voice  `json:"voice"`  // built-in voice name or {"id":"voice_1234"}
	Format string `json:"format"` // "wav" | "aac" | "mp3" | "flac" | "opus" | "pcm16"
}

// Voice is the union of a built-in voice name string and a custom voice
// reference object {"id":"..."}. Built-in voices: alloy, ash, ballad, coral,
// echo, fable, nova, onyx, sage, shimmer, marin, cedar.
type Voice struct {
	Name *string // populated when voice is a plain string, e.g. "alloy"
	ID   *string // populated when voice is {"id":"voice_1234"}
}

// NewNamedVoice builds a Voice from a built-in voice name.
func NewNamedVoice(name string) Voice { return Voice{Name: &name} }

// NewCustomVoice builds a Voice from a custom voice id.
func NewCustomVoice(id string) Voice { return Voice{ID: &id} }

func (v Voice) MarshalJSON() ([]byte, error) {
	if v.ID != nil {
		return json.Marshal(map[string]string{"id": *v.ID})
	}
	if v.Name != nil {
		return json.Marshal(*v.Name)
	}
	return []byte("null"), nil
}

func (v *Voice) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		v.Name = &s
		return nil
	}
	var obj struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(b, &obj); err != nil {
		return err
	}
	v.ID = &obj.ID
	return nil
}

// FunctionCall is the deprecated union of "none"|"auto" and {"name":...} used
// by the request "function_call" field. Prefer tool_choice.
type FunctionCall struct {
	Mode string  // "none" | "auto"
	Name *string // {"name":"..."}
}

func (f FunctionCall) MarshalJSON() ([]byte, error) {
	if f.Name != nil {
		return json.Marshal(map[string]string{"name": *f.Name})
	}
	return json.Marshal(f.Mode)
}

func (f *FunctionCall) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		return json.Unmarshal(b, &f.Mode)
	}
	var obj struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(b, &obj); err != nil {
		return err
	}
	f.Name = &obj.Name
	return nil
}

// Function describes a callable function for the deprecated request "functions"
// array. Use FunctionDefinition via Tool instead.
type Function struct {
	Name        string          `json:"name"`                  // identifier used when calling
	Description string          `json:"description,omitempty"` // human-readable summary
	Parameters  json.RawMessage `json:"parameters,omitempty"`  // JSON schema for arguments
}

// ModerationPolicy is the policy applied to request input and output.
type ModerationPolicy struct {
	Input  *ModerationPolicyMode `json:"input,omitempty"`  // input moderation policy
	Output *ModerationPolicyMode `json:"output,omitempty"` // output moderation policy
}

// ModerationConfig configures moderation on request input and generated output.
type ModerationConfig struct {
	Model  string            `json:"model,omitempty"`  // moderation model, e.g. "omni-moderation-latest"
	Policy *ModerationPolicy `json:"policy,omitempty"` // input/output moderation policy
}

// ModerationPolicyMode selects the moderation mode for input or output.
type ModerationPolicyMode struct {
	Mode string `json:"mode"` // "score" | "block"
}

// Prediction supplies static predicted output content to speed up regeneration.
type Prediction struct {
	Type    string            `json:"type"`    // always "content"
	Content PredictionContent `json:"content"` // content to match during generation
}

// PredictionContent is the union of a plain string and an array of text content
// parts, matching the Prediction "content" field.
type PredictionContent struct {
	String *string       // populated when content is a plain string
	Parts  []ContentPart // populated when content is an array of parts
}

func (p PredictionContent) MarshalJSON() ([]byte, error) {
	if p.String != nil {
		return json.Marshal(*p.String)
	}
	if p.Parts != nil {
		return json.Marshal(p.Parts)
	}
	return []byte("null"), nil
}

func (p *PredictionContent) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		p.String = &s
		return nil
	}
	var parts []ContentPart
	if err := json.Unmarshal(b, &parts); err != nil {
		return err
	}
	p.Parts = parts
	return nil
}

// PromptCacheOptions configures prompt caching. Supported for gpt-5.6 and
// later. By default OpenAI chooses one implicit cache breakpoint.
type PromptCacheOptions struct {
	Mode string `json:"mode,omitempty"` // "implicit" (default) | "explicit"
	TTL  string `json:"ttl,omitempty"`  // minimum cache lifetime; only "30m" supported
}

// StopOrList is the union of a single stop string and an array of stop strings.
type StopOrList struct {
	String *string  // populated when stop is a single string
	List   []string // populated when stop is an array of strings
}

// NewStop builds a StopOrList from a single stop string.
func NewStop(s string) StopOrList { return StopOrList{String: &s} }

// NewStopList builds a StopOrList from a slice of stop strings.
func NewStopList(l []string) StopOrList { return StopOrList{List: l} }

func (s StopOrList) MarshalJSON() ([]byte, error) {
	if s.String != nil {
		return json.Marshal(*s.String)
	}
	if s.List != nil {
		return json.Marshal(s.List)
	}
	return []byte("null"), nil
}

func (s *StopOrList) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		var str string
		if err := json.Unmarshal(b, &str); err != nil {
			return err
		}
		s.String = &str
		return nil
	}
	var l []string
	if err := json.Unmarshal(b, &l); err != nil {
		return err
	}
	s.List = l
	return nil
}

// StreamOptions configures streaming response behavior. Only set when
// stream is true.
type StreamOptions struct {
	IncludeObfuscation *bool `json:"include_obfuscation,omitempty"` // enable stream obfuscation to normalize payload sizes
	IncludeUsage       bool  `json:"include_usage,omitempty"`       // request a final usage frame
}

// ToolChoice is the union of a mode string ("none"|"auto"|"required") and the
// type-discriminated selection objects:
//
//	{"type":"function","function":{"name":...}}        -> Type="function", Name=<fn>
//	{"type":"custom","custom":{"name":...}}            -> Type="custom",   Name=<tool>
//	{"type":"allowed_tools","allowed_tools":{...}}     -> Type="allowed_tools", AllowedTools=<spec>
//
// The wire JSON is a bare string for the mode variants and an object for the
// type variants, so Marshal/Unmarshal are custom. When Mode is set (non-empty)
// the value marshals as a JSON string; otherwise it marshals as an object built
// from Type, Name, and AllowedTools.
type ToolChoice struct {
	Mode         string            // "none" | "auto" | "required"; non-empty selects the string variant.
	Type         string            // "function" | "custom" | "allowed_tools"; non-empty selects the object variant.
	Name         string            // tool name for Type == "function" or "custom".
	AllowedTools *AllowedToolsSpec // present when Type == "allowed_tools".
}

// ToolChoiceMode builds a string-variant ToolChoice: "none" | "auto" | "required".
func ToolChoiceMode(mode string) ToolChoice { return ToolChoice{Mode: mode} }

// ToolChoiceFunction builds a ToolChoice pinning a specific function.
func ToolChoiceFunction(name string) ToolChoice {
	return ToolChoice{Type: "function", Name: name}
}

// ToolChoiceCustom builds a ToolChoice pinning a specific custom tool.
func ToolChoiceCustom(name string) ToolChoice {
	return ToolChoice{Type: "custom", Name: name}
}

// ToolChoiceAllowedTools builds a ToolChoice constraining the model to a
// pre-defined set of tools.
func ToolChoiceAllowedTools(mode string, tools []map[string]any) ToolChoice {
	return ToolChoice{Type: "allowed_tools", AllowedTools: &AllowedToolsSpec{Mode: mode, Tools: tools}}
}

// MarshalJSON emits a bare JSON string for the mode variant and a type-tagged
// object for the object variants.
func (c ToolChoice) MarshalJSON() ([]byte, error) {
	if c.Mode != "" {
		return json.Marshal(c.Mode)
	}
	switch c.Type {
	case "function":
		return json.Marshal(struct {
			Type     string `json:"type"`
			Function struct {
				Name string `json:"name"`
			} `json:"function"`
		}{Type: "function", Function: struct {
			Name string `json:"name"`
		}{Name: c.Name}})
	case "custom":
		return json.Marshal(struct {
			Type   string `json:"type"`
			Custom struct {
				Name string `json:"name"`
			} `json:"custom"`
		}{Type: "custom", Custom: struct {
			Name string `json:"name"`
		}{Name: c.Name}})
	case "allowed_tools":
		return json.Marshal(struct {
			Type         string            `json:"type"`
			AllowedTools *AllowedToolsSpec `json:"allowed_tools"`
		}{Type: "allowed_tools", AllowedTools: c.AllowedTools})
	}
	return []byte("null"), nil
}

// UnmarshalJSON decodes a JSON string into Mode and dispatches JSON objects on
// the "type" field into the matching object variant.
func (c *ToolChoice) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		return json.Unmarshal(b, &c.Mode)
	}
	var probe struct {
		Type     string `json:"type"`
		Function *struct {
			Name string `json:"name"`
		} `json:"function"`
		Custom *struct {
			Name string `json:"name"`
		} `json:"custom"`
		AllowedTools *AllowedToolsSpec `json:"allowed_tools"`
	}
	if err := json.Unmarshal(b, &probe); err != nil {
		return err
	}
	c.Type = probe.Type
	switch probe.Type {
	case "function":
		if probe.Function != nil {
			c.Name = probe.Function.Name
		}
	case "custom":
		if probe.Custom != nil {
			c.Name = probe.Custom.Name
		}
	case "allowed_tools":
		c.AllowedTools = probe.AllowedTools
	default:
		// Fallback: treat as a named function choice (legacy shape).
		c.Type = "function"
		if probe.Function != nil {
			c.Name = probe.Function.Name
		}
	}
	return nil
}

// WebSearchOptions configures the built-in web search tool.
type WebSearchOptions struct {
	SearchContextSize string        `json:"search_context_size,omitempty"` // "low" | "medium" | "high". Default "medium".
	UserLocation      *UserLocation `json:"user_location,omitempty"`       // approximate location for the search
}

// UserLocation provides approximate location parameters for a web search.
type UserLocation struct {
	Type        string             `json:"type"` // "approximate"
	Approximate UserLocationApprox `json:"approximate"`
}

// UserLocationApprox carries the approximate location fields.
type UserLocationApprox struct {
	City     string `json:"city,omitempty"`     // e.g. "San Francisco"
	Country  string `json:"country,omitempty"`  // ISO 3166-1 two-letter code, e.g. "US"
	Region   string `json:"region,omitempty"`   // e.g. "California"
	Timezone string `json:"timezone,omitempty"` // IANA timezone, e.g. "America/Los_Angeles"
}
