package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"

	"agentstudy/internal/ai"
	"agentstudy/internal/chat"
)

type Server struct {
	chatService *chat.Service
	logger      *log.Logger
	mux         *http.ServeMux
}

type chatRequest struct {
	Messages []ai.Message `json:"messages"`
}

type chatResponse struct {
	Reply string   `json:"reply"`
	Usage ai.Usage `json:"usage"`
}

func NewServer(chatService *chat.Service, logger *log.Logger) *Server {
	server := &Server{
		chatService: chatService,
		logger:      logger,
		mux:         http.NewServeMux(),
	}
	server.routes()
	return server
}

func (s *Server) Router() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("POST /v1/chat", s.handleChat)
	s.mux.HandleFunc("POST /v1/chat/stream", s.handleChatStream)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeChatRequest(w, r)
	if !ok {
		return
	}

	resp, err := s.chatService.Reply(r.Context(), req.Messages)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, chatResponse{
		Reply: resp.Content,
		Usage: resp.Usage,
	})
}

func (s *Server) handleChatStream(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeChatRequest(w, r)
	if !ok {
		return
	}

	events, err := s.chatService.StreamReply(r.Context(), req.Messages)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "streaming is not supported"})
		return
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)

	for event := range events {
		if event.Err != nil {
			s.logger.Printf("chat stream failed error=%v", event.Err)
			writeSSE(w, "error", map[string]string{"message": event.Err.Error()})
			flusher.Flush()
			return
		}
		if event.Done {
			writeSSE(w, "done", map[string]bool{"done": true})
			flusher.Flush()
			return
		}

		writeSSE(w, "message", map[string]string{"delta": event.Delta})
		flusher.Flush()
	}
}

func decodeChatRequest(w http.ResponseWriter, r *http.Request) (chatRequest, bool) {
	defer r.Body.Close()

	var req chatRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
		return chatRequest{}, false
	}

	return req, true
}

func (s *Server) writeServiceError(w http.ResponseWriter, err error) {
	if errors.Is(err, chat.ErrEmptyMessages) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	s.logger.Printf("chat request failed error=%v", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func writeSSE(w http.ResponseWriter, event string, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		data = []byte(`{"error":"failed to encode event"}`)
	}
	fmt.Fprintf(w, "event: %s\n", event)
	fmt.Fprintf(w, "data: %s\n\n", data)
}
