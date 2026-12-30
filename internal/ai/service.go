package ai

import (
	"context"
	"fmt"
	"strings"

	"real-time-chat-api/internal/logger"
)

type Service struct {
	llm  *Client
	repo *Repository
	// botUserID is the ID of the AI bot user in the users table
	botUserID int64
	maxTurns  int
}

func NewService(llm *Client, repo *Repository, botUserID int64, maxTurns int) *Service {
	return &Service{llm: llm, repo: repo, botUserID: botUserID, maxTurns: maxTurns}
}

func (s *Service) BotUserID() int64 { return s.botUserID }

// GenerateReply runs RAG: embed query, retrieve top-K, combine with recent turns, call LLM.
func (s *Service) GenerateReply(ctx context.Context, roomID int64, query string) (string, error) {
	cfg, err := s.repo.GetConfig(ctx, roomID)
	if err != nil {
		// fall back to defaults if no config row yet
		cfg = &Config{
			RoomID:       roomID,
			Enabled:      true,
			SystemPrompt: "You are a helpful assistant in a group chat.",
			Model:        "gpt-4o-mini",
			Temperature:  0.7,
			TopK:         5,
		}
	}
	if !cfg.Enabled {
		return "", nil
	}

	// 1) Embed the user's question
	emb, err := s.llm.Embed(ctx, query)
	if err != nil {
		return "", fmt.Errorf("embed: %w", err)
	}

	// 2) Retrieve similar past messages (RAG context)
	relevant, err := s.repo.SearchRelevant(ctx, roomID, emb, cfg.TopK)
	if err != nil {
		logger.Warn("rag search: %v", err)
	}

	// 3) Recent conversation turns (short-term memory)
	recent, err := s.repo.RecentMessages(ctx, roomID, s.maxTurns)
	if err != nil {
		logger.Warn("recent messages: %v", err)
	}

	// 4) Build prompt
	var prompt strings.Builder
	prompt.WriteString(cfg.SystemPrompt)
	if len(relevant) > 0 {
		prompt.WriteString("\n\nRelevant context from earlier in this room:\n")
		for _, r := range relevant {
			prompt.WriteString("- " + r + "\n")
		}
	}
	prompt.WriteString("\nUse the context above if relevant; otherwise answer directly and concisely.")

	messages := []ChatMessage{
		{Role: "system", Content: prompt.String()},
	}
	for _, r := range recent {
		messages = append(messages, ChatMessage{Role: r.Role, Content: r.Content})
	}
	messages = append(messages, ChatMessage{Role: "user", Content: query})

	// 5) Call LLM
	reply, err := s.llm.Chat(ctx, messages, cfg.Temperature)
	if err != nil {
		return "", fmt.Errorf("chat: %w", err)
	}
	return reply, nil
}

// IndexMessage embeds and stores a message for future retrieval.
func (s *Service) IndexMessage(ctx context.Context, messageID, roomID int64, content string) {
	if strings.TrimSpace(content) == "" {
		return
	}
	emb, err := s.llm.Embed(ctx, content)
	if err != nil {
		logger.Warn("index embed: %v", err)
		return
	}
	if err := s.repo.SaveEmbedding(ctx, messageID, roomID, emb); err != nil {
		logger.Warn("index save: %v", err)
	}
}

func (s *Service) UpsertConfig(ctx context.Context, c *Config) error {
	return s.repo.UpsertConfig(ctx, c)
}

func (s *Service) GetConfig(ctx context.Context, roomID int64) (*Config, error) {
	return s.repo.GetConfig(ctx, roomID)
}