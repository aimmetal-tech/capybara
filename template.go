package main

import (
	"context"
	"log"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

func createTemplate() prompt.ChatTemplate {
	return prompt.FromMessages(schema.FString,

		schema.SystemMessage("你是一个{role}，你现在被我赋予了生命"),

		schema.MessagesPlaceholder("chat_history", true),

		schema.UserMessage("你好啊!{name}!"))
}

func createMessagesFromTemplate() []*schema.Message {
	template := createTemplate()
	messages, err := template.Format(context.Background(), map[string]any{
		"role": "卡皮巴拉",
		"name": "噜噜",
		"chat_history": []*schema.Message{
			schema.UserMessage("我叫liuliurq, 你叫什么名字?"),
			schema.AssistantMessage("我是噜噜", nil),
		},
	})
	if err != nil {
		log.Fatalf("format template failed: %v\n", err)
	}
	return messages
}
