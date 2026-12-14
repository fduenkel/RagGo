package app

import (
	"context"
	"ragGO/chat"
	"ragGO/config"
	"ragGO/llm"
)

// Run is the program's main loop.
func Run(ctx context.Context, cfg config.Config) error {
	client := llm.New(cfg)
	return chat.RunREPL(ctx, client, chat.Options{
		SystemPromptFile: cfg.SystemPromptFile,
	})
}
