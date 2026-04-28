package ai

import (
	"context"
	"log"
)

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Messages []Message
}

type ChatResponse struct {
	Content string `json:"content"`
	Usage   Usage  `json:"usage"`
}

type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

type StreamEvent struct {
	Delta string
	Done  bool
	Err   error
}

type Provider interface {
	Chat(ctx context.Context, req ChatRequest) (ChatResponse, error)
	StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error)
}

func NewProvider(name string, logger *log.Logger) Provider {
	switch name {
	case "mock", "":
		return NewMockProvider(logger)
	default:
		logger.Printf("unknown AI provider, fallback to mock provider=%s", name)
		return NewMockProvider(logger)
	}
}
