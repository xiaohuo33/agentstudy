package ai

import (
	"context"
	"log"
	"strings"
	"time"
	"unicode/utf8"
)

type MockProvider struct {
	logger *log.Logger
}

func NewMockProvider(logger *log.Logger) *MockProvider {
	return &MockProvider{logger: logger}
}

func (p *MockProvider) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	select {
	case <-ctx.Done():
		return ChatResponse{}, ctx.Err()
	default:
	}

	reply := p.reply(req.Messages)
	inputTokens := estimateTokens(messagesText(req.Messages))
	outputTokens := estimateTokens(reply)

	return ChatResponse{
		Content: reply,
		Usage: Usage{
			InputTokens:  inputTokens,
			OutputTokens: outputTokens,
			TotalTokens:  inputTokens + outputTokens,
		},
	}, nil
}

func (p *MockProvider) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	reply := p.reply(req.Messages)
	ch := make(chan StreamEvent)

	go func() {
		defer close(ch)

		for _, chunk := range splitForStream(reply, 8) {
			select {
			case <-ctx.Done():
				ch <- StreamEvent{Err: ctx.Err()}
				return
			case ch <- StreamEvent{Delta: chunk}:
				time.Sleep(120 * time.Millisecond)
			}
		}

		ch <- StreamEvent{Done: true}
	}()

	return ch, nil
}

func (p *MockProvider) reply(messages []Message) string {
	lastUser := "你好，我已经准备好开始学习 AI 后端开发。"
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == RoleUser && strings.TrimSpace(messages[i].Content) != "" {
			lastUser = strings.TrimSpace(messages[i].Content)
			break
		}
	}

	return "这是 mock 模型回复。当前项目已经预留了 AI Provider 接口，后面可以替换成 OpenAI、Ollama 或其他模型。你刚才说：" + lastUser
}

func messagesText(messages []Message) string {
	var builder strings.Builder
	for _, msg := range messages {
		builder.WriteString(string(msg.Role))
		builder.WriteString(":")
		builder.WriteString(msg.Content)
		builder.WriteString("\n")
	}
	return builder.String()
}

func estimateTokens(text string) int {
	runes := utf8.RuneCountInString(text)
	if runes == 0 {
		return 0
	}
	return runes/4 + 1
}

func splitForStream(text string, size int) []string {
	if size <= 0 {
		return []string{text}
	}

	runes := []rune(text)
	chunks := make([]string, 0, len(runes)/size+1)
	for start := 0; start < len(runes); start += size {
		end := start + size
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, string(runes[start:end]))
	}
	return chunks
}
