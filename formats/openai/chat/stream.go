package chat

import (
	. "github.com/morphism-ai/llm-polyglot/formats/openai"
)

// Chunk is a streamed chat.completion.chunk returned by POST /v1/chat/completions
// when stream is true. Each SSE event carries one Chunk;
type Chunk struct {
	ID                string        `json:"id"`                           // Unique identifier for the chat completion. Each chunk has the same ID.
	Choices           []ChunkChoice `json:"choices,omitempty"`            // A list of chat completion choices. More than one if n>1. Empty in the last chunk when stream_options.include_usage=true.
	Created           int64         `json:"created"`                      // Unix timestamp (seconds) of creation. Each chunk has the same timestamp.
	Model             string        `json:"model"`                        // The model used for the chat completion.
	Object            string        `json:"object"`                       // "chat.completion.chunk".
	Moderation        *Moderation   `json:"moderation,omitempty"`         // Moderation results, if requested.
	ServiceTier       ServiceTier   `json:"service_tier,omitempty"`       // Processing tier used.
	SystemFingerprint string        `json:"system_fingerprint,omitempty"` // Deprecated: Backend configuration fingerprint.
	Usage             *Usage        `json:"usage,omitempty"`              // Only present when stream_options.include_usage=true; null except the last chunk, which holds totals for the whole request (may be absent if the stream is interrupted).
}

// ChunkChoice is one candidate completion in a streamed chat completion chunk.
type ChunkChoice struct {
	FinishReason FinishReason `json:"finish_reason,omitempty"` // null until the final chunk for this choice.
	Index        int64        `json:"index"`                   // The index of the choice in the list.
	Logprobs     *Logprobs    `json:"logprobs,omitempty"`      // Log probability information, or null.
	Delta        Message      `json:"delta"`                   // Incremental message delta for this chunk.
}
