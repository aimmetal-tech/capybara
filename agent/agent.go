package agent

import (
	"context"
	"log"

	"github.com/aimmetal-tech/capybara/model"
	"github.com/cloudwego/eino/adk"
)

// CreateAgent 创建一个新的Agent
func CreateAgent(ctx context.Context, instruction string) *adk.ChatModelAgent {
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "capybara",
		Description: "A cute capybara accompanying user.",
		Instruction: instruction,
		Model:       model.CreateOpenAIChatModel(ctx),
	})
	if err != nil {
		log.Fatalf("create agent failed: %v", err)
	}
	return agent
}
