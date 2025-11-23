package brain

import (
	"context"
	"database/sql"
	"os"

	"google.golang.org/genai"
)

func NewAgent(ctx context.Context, db *sql.DB, tools ...*genai.Tool) (*Agent, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  os.Getenv("GEMINI_API_KEY"),
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, err
	}

	agent := &Agent{
		client: client,
		db:     db,
		model:  "gemini-2.0-flash",
		config: &genai.GenerateContentConfig{
			SystemInstruction: genai.NewContentFromText(agentPrompt, genai.RoleModel),
			Tools:             append(internalTools(), tools...),
		},
		memory: []*genai.Content{},
	}

	return agent, nil
}
