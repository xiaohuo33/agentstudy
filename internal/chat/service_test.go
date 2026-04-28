package chat

import (
	"context"
	"errors"
	"testing"

	"agentstudy/internal/ai"
)

type fakeProvider struct {
	got []ai.Message
}

func (p *fakeProvider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error) {
	p.got = req.Messages
	return ai.ChatResponse{Content: "ok"}, nil
}

func (p *fakeProvider) StreamChat(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamEvent, error) {
	p.got = req.Messages
	ch := make(chan ai.StreamEvent, 1)
	ch <- ai.StreamEvent{Done: true}
	close(ch)
	return ch, nil
}

func TestReplyNormalizesMessages(t *testing.T) {
	provider := &fakeProvider{}
	service := NewService(provider)

	resp, err := service.Reply(context.Background(), []ai.Message{
		{Role: ai.RoleUser, Content: "  hello  "},
		{Role: ai.RoleAssistant, Content: " "},
	})
	if err != nil {
		t.Fatalf("Reply() error = %v", err)
	}
	if resp.Content != "ok" {
		t.Fatalf("Reply() content = %q", resp.Content)
	}
	if len(provider.got) != 1 {
		t.Fatalf("provider got %d messages, want 1", len(provider.got))
	}
	if provider.got[0].Content != "hello" {
		t.Fatalf("content = %q, want hello", provider.got[0].Content)
	}
}

func TestReplyRejectsEmptyMessages(t *testing.T) {
	service := NewService(&fakeProvider{})

	_, err := service.Reply(context.Background(), nil)
	if !errors.Is(err, ErrEmptyMessages) {
		t.Fatalf("Reply() error = %v, want ErrEmptyMessages", err)
	}
}
