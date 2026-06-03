package agent

import (
	"context"
	"log"

	"github.com/aimmetal-tech/capybara/agent/tools"
	"github.com/aimmetal-tech/capybara/llm"
	"github.com/cloudwego/eino/adk"
	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
)

// CreateAgent 创建一个新的Agent
func CreateAgent(ctx context.Context, instruction string) *adk.ChatModelAgent {
	waveHandTool, err := tools.NewWaveHandTool()
	if err != nil {
		log.Fatalf("create tools failed: %v", err)
	}
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "capybara",
		Description: "A cute capybara accompanying user.",
		Instruction: instruction,
		Model:       llm.CreateOpenAIChatModel(ctx),
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []einotool.BaseTool{waveHandTool},
			},
		},
	})
	if err != nil {
		log.Fatalf("create agent failed: %v", err)
	}
	return agent
}
