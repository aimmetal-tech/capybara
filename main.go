package main

import (
	"context"
	"log"
)

func main() {
	ctx := context.Background()

	messages := createMessagesFromTemplate()
	chatModel := createOpenAIChatModel(ctx)
	result := generate(ctx, chatModel, messages)
	log.Print(result)
}
