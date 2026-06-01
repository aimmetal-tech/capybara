package main

import (
	"context"
	"log"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

func generate(ctx context.Context, chatModel model.ToolCallingChatModel, messages []*schema.Message) *schema.Message {
	result, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Fatalf("chatModel generate failed: %v", err)
	}
	return result
}

func stream(ctx context.Context, chatModel model.ToolCallingChatModel, messages []*schema.Message) *schema.StreamReader[*schema.Message] {
	result, err := chatModel.Stream(ctx, messages)
	if err != nil {
		log.Fatalf("chatModel stream failed: %v", err)
	}
	return result
}
