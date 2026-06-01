package main

import (
	"context"
	"fmt"
)

func main() {
	ctx := context.Background()

	messages := createMessagesFromTemplate()
	chatModel := createOpenAIChatModel(ctx)
	isStream := true
	if isStream {
		sr := stream(ctx, chatModel, messages)
		reportStream(sr)
		return
	}
	result := generate(ctx, chatModel, messages)
	fmt.Println(result.Content)
}
