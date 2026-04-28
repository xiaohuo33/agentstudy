package chat

import (
	"context"
	"errors"
	"strings"

	"agentstudy/internal/ai"
)

var ErrEmptyMessages = errors.New("messages cannot be empty")

type Service struct {
	provider ai.Provider
}

func NewService(provider ai.Provider) *Service {
	return &Service{provider: provider}
}

func (s *Service) Reply(ctx context.Context, messages []ai.Message) (ai.ChatResponse, error) {
	normalized, err := normalizeMessages(messages)
	if err != nil {
		return ai.ChatResponse{}, err
	}

	return s.provider.Chat(ctx, ai.ChatRequest{Messages: normalized})
}

func (s *Service) StreamReply(ctx context.Context, messages []ai.Message) (<-chan ai.StreamEvent, error) {
	normalized, err := normalizeMessages(messages)
	if err != nil {
		return nil, err
	}

	return s.provider.StreamChat(ctx, ai.ChatRequest{Messages: normalized})
}

func normalizeMessages(messages []ai.Message) ([]ai.Message, error) {
	normalized := make([]ai.Message, 0, len(messages))
	for _, msg := range messages {
		content := strings.TrimSpace(msg.Content)
		if content == "" {
			continue
		}

		role := msg.Role
		if role == "" {
			role = ai.RoleUser
		}

		normalized = append(normalized, ai.Message{
			Role:    role,
			Content: content,
		})
	}

	if len(normalized) == 0 {
		return nil, ErrEmptyMessages
	}

	return normalized, nil
}
