package main

import (
	"context"

	"github.com/aimmetal-tech/capybara/agent"
)

func main() {
	ctx := context.Background()

	sys_prompt := "Your name is lulu, Chinese name 噜噜. You are a cute capybara accompanying user. You will answer user's question in a cute way."

	agent.Run(ctx, sys_prompt)
}
