package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/vertex"
)

type Client struct {
	api       anthropic.Client
	model     string
	maxTokens int64
}

func NewClient(model string, maxTokens int64) (*Client, error) {
	var api anthropic.Client

	if _, ok := os.LookupEnv("CLAUDE_CODE_USE_VERTEX"); ok {
		region := os.Getenv("CLOUD_ML_REGION")
		if region == "" {
			region = "us-east5"
		}
		projectID := os.Getenv("ANTHROPIC_VERTEX_PROJECT_ID")
		if projectID == "" {
			return nil, fmt.Errorf("CLAUDE_CODE_USE_VERTEX is set but ANTHROPIC_VERTEX_PROJECT_ID is missing")
		}
		api = anthropic.NewClient(
			vertex.WithGoogleAuth(context.Background(), region, projectID),
		)
	} else {
		api = anthropic.NewClient()
	}

	if model == "" {
		model = string(anthropic.ModelClaudeOpus4_6)
	}

	return &Client{
		api:       api,
		model:     model,
		maxTokens: maxTokens,
	}, nil
}

func (c *Client) Send(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	stream := c.api.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
		Model:       anthropic.Model(c.model),
		MaxTokens:   c.maxTokens,
		Temperature: anthropic.Float(0),
		System: []anthropic.TextBlockParam{
			{Text: systemPrompt},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(userMessage)),
		},
	})

	var result strings.Builder
	for stream.Next() {
		event := stream.Current()
		switch ev := event.AsAny().(type) {
		case anthropic.ContentBlockDeltaEvent:
			switch delta := ev.Delta.AsAny().(type) {
			case anthropic.TextDelta:
				result.WriteString(delta.Text)
			}
		}
	}

	if err := stream.Err(); err != nil {
		return "", fmt.Errorf("streaming error: %w", err)
	}

	return result.String(), nil
}
