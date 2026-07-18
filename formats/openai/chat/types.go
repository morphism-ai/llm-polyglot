package chat

import (
	"encoding/json"

	. "github.com/morphism-ai/llm-polyglot/formats/openai"
)

// ============================================================================
// Chat Completions Format Shared Types
// ============================================================================

// FinishReason is the reason the model stopped generating tokens.
type FinishReason string

const (
	FinishStop          FinishReason = "stop"           // natural stop or stop sequence hit
	FinishLength        FinishReason = "length"         // max tokens reached
	FinishToolCalls     FinishReason = "tool_calls"     // model called a tool
	FinishContentFilter FinishReason = "content_filter" // content omitted by content filter
	FinishFunctionCall  FinishReason = "function_call"  // Deprecated: model called a function
)

// Role is the author role of a message.
type Role string

const (
	RoleDeveloper Role = "developer" // developer instructions
	RoleSystem    Role = "system"    // system instructions
	RoleUser      Role = "user"      // user content
	RoleAssistant Role = "assistant" // model-generated content
	RoleTool      Role = "tool"      // tool call result
	RoleFunction  Role = "function"  // Deprecated: function call result
)

// MessageParam is a single message in the messages array of a Chat Completions
// request. The Role field discriminates which fields are populated:
//
//	"developer" - Content (text only), Name
//	"system"    - Content (text only), Name
//	"user"      - Content (text/image/audio/file), Name
//	"assistant" - Content (text/refusal), Audio, FunctionCall, Name, Refusal, ToolCalls
//	"tool"      - Content (text only), ToolCallID
//	"function"  - Content (plain string), Name  [deprecated]
//
// Content is required for all roles except assistant (which may omit it when
// tool_calls or function_call is set). The wire JSON is a flat object keyed by
// role; no custom marshal/unmarshal is needed.
type MessageParam struct {
	Role         Role                 `json:"role"`                    // "developer" | "system" | "user" | "assistant" | "tool" | "function".
	Content      *MessageContent      `json:"content,omitempty"`       // string or []ContentPart.
	Name         string               `json:"name,omitempty"`          // optional author name (developer/system/user/assistant/function).
	Audio        *AssistantAudioRef   `json:"audio,omitempty"`         // assistant only: reference to a previous audio response.
	FunctionCall *FunctionCallDetails `json:"function_call,omitempty"` // assistant only (deprecated): use tool_calls.
	Refusal      string               `json:"refusal,omitempty"`       // assistant only: declined answer.
	ToolCalls    []ToolCall           `json:"tool_calls,omitempty"`    // assistant only: model-issued calls.
	ToolCallID   string               `json:"tool_call_id,omitempty"`  // tool only: links this message to the call.
}

// NewDeveloperMessage builds a developer-role MessageParam with the given content.
func NewDeveloperMessage(content *MessageContent) *MessageParam {
	return &MessageParam{Role: RoleDeveloper, Content: content}
}

// NewSystemMessage builds a system-role MessageParam with the given content.
func NewSystemMessage(content *MessageContent) *MessageParam {
	return &MessageParam{Role: RoleSystem, Content: content}
}

// NewUserMessage builds a user-role MessageParam with the given content.
func NewUserMessage(content *MessageContent) *MessageParam {
	return &MessageParam{Role: RoleUser, Content: content}
}

// NewAssistantMessage builds an assistant-role MessageParam with the given content.
func NewAssistantMessage(content *MessageContent) *MessageParam {
	return &MessageParam{Role: RoleAssistant, Content: content}
}

// NewToolMessage builds a tool-role MessageParam with the given content and call id.
func NewToolMessage(content *MessageContent, toolCallID string) *MessageParam {
	return &MessageParam{Role: RoleTool, Content: content, ToolCallID: toolCallID}
}

// NewFunctionMessage builds a deprecated function-role MessageParam. Content is
// a plain string, wrapped as a MessageContent string variant.
func NewFunctionMessage(name, content string) *MessageParam {
	c := ContentString(content)
	return &MessageParam{Role: RoleFunction, Name: name, Content: &c}
}

// MessageAudio carries data about an audio response from the model. This is the
// full payload returned on a response message; request-side assistant messages
// only carry an id reference (see AssistantAudioRef).
type MessageAudio struct {
	ID         string `json:"id"`                   // unique identifier for the audio response
	Data       string `json:"data,omitempty"`       // base64-encoded audio bytes
	ExpiresAt  int64  `json:"expires_at,omitempty"` // Unix timestamp (seconds) when audio expires
	Transcript string `json:"transcript,omitempty"` // transcript of the generated audio
}

// ContentPart is a typed content item in a Chat Completions message.
//
// Type values:
//
//	"text"        - plain text (Text);
//	"image_url"   - an image URL (ImageURL);
//	"input_audio" - inline audio (InputAudio);
//	"file"        - a file reference (File);
//	"refusal"     - the model declined to answer (Refusal).
type ContentPart struct {
	Type                  string                 `json:"type"`                              // content part discriminator
	Text                  string                 `json:"text,omitempty"`                    // "text"
	ImageURL              *ImageURL              `json:"image_url,omitempty"`               // "image_url"
	InputAudio            *InputAudio            `json:"input_audio,omitempty"`             // "input_audio"
	File                  *FileReference         `json:"file,omitempty"`                    // "file"
	Refusal               string                 `json:"refusal,omitempty"`                 // "refusal"
	PromptCacheBreakpoint *PromptCacheBreakpoint `json:"prompt_cache_breakpoint,omitempty"` // marks end of a reusable prompt prefix
}

// ImageURL locates an image for an image_url content part.
type ImageURL struct {
	URL    string `json:"url"`              // image URL or base64-encoded image data
	Detail string `json:"detail,omitempty"` // resolution hint: "auto" | "low" | "high"
}

// InputAudio carries inline audio data for an input_audio content part.
type InputAudio struct {
	Data   string `json:"data"`   // base64-encoded audio
	Format string `json:"format"` // "wav" | "mp3"
}

// FileReference identifies a file supplied as a file content part.
type FileReference struct {
	FileData string `json:"file_data,omitempty"` // base64-encoded file data
	FileID   string `json:"file_id,omitempty"`   // ID of an uploaded file
	Filename string `json:"filename,omitempty"`  // name of the file
}

// PromptCacheBreakpoint marks the exact end of a reusable prompt prefix.
type PromptCacheBreakpoint struct {
	Mode string `json:"mode"` // always "explicit"
}

// CustomToolDefinition contains the properties of a custom tool. It is the
// "custom" field of a custom-tool variant of Tool.
type CustomToolDefinition struct {
	Name        string                 `json:"name"`                  // custom tool identifier
	Description string                 `json:"description,omitempty"` // human-readable summary
	Format      *CustomToolInputFormat `json:"format,omitempty"`      // input format; default is unconstrained text
}

// Message is a chat completion message generated by the model. Role is always
// "assistant". This is the response-side message shape; request-side messages
// use the role-specific *MessageParam structs.
type Message struct {
	Role             Role                 `json:"role"`                        // "assistant"
	Content          *MessageContent      `json:"content,omitempty"`           // message contents
	Refusal          string               `json:"refusal,omitempty"`           // declined answer
	Annotations      []Annotation         `json:"annotations,omitempty"`       // url citations etc.
	Audio            *MessageAudio        `json:"audio,omitempty"`             // audio response payload
	FunctionCall     *FunctionCallDetails `json:"function_call,omitempty"`     // deprecated: use tool_calls
	ToolCalls        []ToolCall           `json:"tool_calls,omitempty"`        // model-issued calls
	ReasoningContent string               `json:"reasoning_content,omitempty"` // extension: o-series reasoning text
}

// Annotation is a message annotation, such as a URL citation from web search.
type Annotation struct {
	Type        string      `json:"type"`         // "url_citation"
	URLCitation URLCitation `json:"url_citation"` // citation details
}

// URLCitation is a citation produced when using the web search tool.
type URLCitation struct {
	StartIndex int64  `json:"start_index"` // index of the first character of the citation
	EndIndex   int64  `json:"end_index"`   // index of the last character of the citation
	Title      string `json:"title"`       // title of the web resource
	URL        string `json:"url"`         // URL of the web resource
}

// CustomToolCall is the "custom" field of a custom-tool-call variant of
// ToolCall.
type CustomToolCall struct {
	Input string `json:"input"` // input for the custom tool call
	Name  string `json:"name"`  // name of the custom tool
}

// ToolCall is a call issued by the model.
//
// Type values:
//
//	"function" - a function call (Function populated);
//	"custom"   - a custom tool call (Custom populated).
type ToolCall struct {
	Index    *int                 `json:"index,omitempty"`    // position in streaming tool_calls array
	ID       string               `json:"id,omitempty"`       // call identifier
	Type     string               `json:"type,omitempty"`     // "function" | "custom"
	Function *FunctionCallDetails `json:"function,omitempty"` // present when Type == "function"
	Custom   *CustomToolCall      `json:"custom,omitempty"`   // present when Type == "custom"
}

// Tool declares a tool the model may call.
//
// Type values:
//
//	"function" - a callable function (Function populated);
//	"custom"   - a custom tool (Custom populated).
type Tool struct {
	Type     string                `json:"type"`               // "function" | "custom"
	Function *FunctionDefinition   `json:"function,omitempty"` // present when Type == "function"
	Custom   *CustomToolDefinition `json:"custom,omitempty"`   // present when Type == "custom"
}

// AllowedToolsSpec constrains the tools the model may call.
type AllowedToolsSpec struct {
	Mode  string           `json:"mode"`  // "auto" | "required"
	Tools []map[string]any `json:"tools"` // tool definitions, e.g. {"type":"function","function":{"name":"..."}}
}

// MessageContent is the union of a plain string and an array of ContentPart,
// matching the Chat Completions message "content" field.
type MessageContent struct {
	String *string       // populated when content is a plain string
	Parts  []ContentPart // populated when content is an array of typed parts
}

// ContentString builds a MessageContent from a plain string.
func ContentString(s string) MessageContent { return MessageContent{String: &s} }

// ContentParts builds a MessageContent from a slice of content parts.
func ContentParts(parts []ContentPart) MessageContent { return MessageContent{Parts: parts} }

// MarshalJSON encodes the populated variant: string when String is set, array
// when Parts is set, and null when neither is set.
func (m MessageContent) MarshalJSON() ([]byte, error) {
	if m.String != nil {
		return json.Marshal(*m.String)
	}
	if m.Parts != nil {
		return json.Marshal(m.Parts)
	}
	return []byte("null"), nil
}

// UnmarshalJSON decodes a JSON string into String and a JSON array into Parts.
func (m *MessageContent) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		m.String = &s
		return nil
	}
	var p []ContentPart
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	m.Parts = p
	return nil
}

// AssistantAudioRef references a previous audio response from the model. It is
// the {id} shape used on MessageParam.Audio (assistant role); the full payload
// is MessageAudio on response messages.
type AssistantAudioRef struct {
	ID string `json:"id"` // unique identifier for a previous audio response
}

// FunctionCallDetails carries the name and serialized arguments of a function
// call. It is the shape used by assistant "tool_calls" entries and the
// deprecated assistant "function_call" field.
type FunctionCallDetails struct {
	Arguments string `json:"arguments"` // JSON-encoded arguments, as generated by the model
	Name      string `json:"name"`      // function name to call
}

// Logprobs holds log probability information for a choice.
type Logprobs struct {
	Content []TokenLogprob `json:"content"` // content token logprobs
	Refusal []TokenLogprob `json:"refusal"` // refusal token logprobs
}

// TokenLogprob is a single token with its log probability.
type TokenLogprob struct {
	Token       string         `json:"token"`                  // the token
	Bytes       []int64        `json:"bytes,omitempty"`        // UTF-8 byte representation of the token
	Logprob     float64        `json:"logprob"`                // log probability of the token
	TopLogprobs []TokenLogprob `json:"top_logprobs,omitempty"` // likely tokens at this position
}

// Moderation contains moderation results for the request input and/or generated output.
type Moderation struct {
	Input  ModerationResults `json:"input"`  // moderation for the input
	Output ModerationResults `json:"output"` // moderation for the output
}

// ModerationResults is either successful moderation results or an error.
// Discriminated by the Type field.
type ModerationResults struct {
	Type string `json:"type"` // "moderation_results" | "error"

	// Present when Type == "moderation_results"
	Model   string             `json:"model,omitempty"`   // moderation model used
	Results []ModerationResult `json:"results,omitempty"` // list of moderation results

	// Present when Type == "error"
	Code    string `json:"code,omitempty"`    // error code
	Message string `json:"message,omitempty"` // error message
}

// ModerationResult is a single successful moderation result for input or output.
type ModerationResult struct {
	Type                      string              `json:"type"`                         // always "moderation_result"
	Model                     string              `json:"model"`                        // moderation model that produced this result
	Flagged                   bool                `json:"flagged"`                      // true if any category was triggered
	Categories                map[string]bool     `json:"categories"`                   // category → flagged
	CategoryScores            map[string]float64  `json:"category_scores"`              // category → confidence score
	CategoryAppliedInputTypes map[string][]string `json:"category_applied_input_types"` // category → ["text"|"image"]
}

// Usage reports token consumption.
type Usage struct {
	PromptTokens            int64                    `json:"prompt_tokens"`                       // input tokens
	CompletionTokens        int64                    `json:"completion_tokens"`                   // output tokens
	TotalTokens             int64                    `json:"total_tokens"`                        // input + output
	PromptTokensDetails     *PromptTokensDetails     `json:"prompt_tokens_details,omitempty"`     // breakdown of prompt tokens
	CompletionTokensDetails *CompletionTokensDetails `json:"completion_tokens_details,omitempty"` // breakdown of completion tokens
}

// PromptTokensDetails breaks down prompt token usage.
type PromptTokensDetails struct {
	AudioTokens      int64 `json:"audio_tokens,omitempty"`       // audio input tokens in the prompt
	CachedTokens     int64 `json:"cached_tokens,omitempty"`      // cached tokens in the prompt
	CacheWriteTokens int64 `json:"cache_write_tokens,omitempty"` // tokens written to cache
}

// CompletionTokensDetails breaks down completion token usage.
type CompletionTokensDetails struct {
	ReasoningTokens          int64 `json:"reasoning_tokens,omitempty"`           // tokens generated for reasoning
	AudioTokens              int64 `json:"audio_tokens,omitempty"`               // audio output tokens
	AcceptedPredictionTokens int64 `json:"accepted_prediction_tokens,omitempty"` // prediction tokens that appeared in the completion
	RejectedPredictionTokens int64 `json:"rejected_prediction_tokens,omitempty"` // prediction tokens that did not appear
}
