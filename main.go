package main

import (
	"context"
	"fmt"
)

func main() {
	ctx := context.Background()

	messages := createMessagesFromTemplate()
	chatModel := createOpenAIChatModel(ctx)
	result := generate(ctx, chatModel, messages)
	fmt.Println(result.Content)
}
