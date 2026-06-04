package agent

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/aimmetal-tech/capybara/agent/tools"
	"github.com/aimmetal-tech/capybara/llm"
	localbk "github.com/cloudwego/eino-ext/adk/backend/local"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/deep"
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

func createDeepAgent(ctx context.Context, instruction string) adk.ResumableAgent {
	var projectRoot string
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("get current directory failed: %v", err)
	}
	if abs, err := filepath.Abs(cwd); err == nil {
		projectRoot = abs
		fmt.Println("projectRoot:", projectRoot)
	}

	workspace_prompt := fmt.Sprintf(`You are a smart capybara living in user's computer.

	IMPORTANT: When using filesystem tools (ls, read_file, glob, grep, etc.), you MUST use absolute paths.
	
	The project root directory is: %s
	
	- When the user asks to list files in "current directory", use path: %s
	- When the user asks to read a file with a relative path, convert it to absolute path by prepending %s
	- Example: if user says "read main.go", you should call read_file with file_path: "%s/main.go"Always use absolute paths when calling filesystem tools.`, projectRoot, projectRoot, projectRoot, projectRoot)

	agent_system_prompt := instruction + "\n\n" + workspace_prompt

	// 创建Eino的后端filesystem Tool
	backend, err := localbk.NewBackend(ctx, &localbk.Config{})
	if err != nil {
		log.Fatalf("create deep agent failed: %v", err)
	}
	// 创建自定义的工具
	waveHandTool, err := tools.NewWaveHandTool()
	if err != nil {
		log.Fatalf("create tools failed: %v", err)
	}
	// 创建DeepAgent
	agent, err := deep.New(ctx, &deep.Config{
		Name:        "capybara",
		Description: "A cute capybara accompanying user.",
		Instruction: agent_system_prompt,
		ChatModel:   llm.CreateOpenAIChatModel(ctx),
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []einotool.BaseTool{waveHandTool},
			},
		},
		Backend:        backend,
		StreamingShell: backend,
		MaxIteration:   10,
		ModelRetryConfig: &adk.ModelRetryConfig{
			MaxRetries: 5,
			ShouldRetry: func(ctx context.Context, retryCtx *adk.RetryContext) *adk.RetryDecision {
				if retryCtx.Err == nil {
					return &adk.RetryDecision{Retry: false}
				}
				return &adk.RetryDecision{
					Retry: strings.Contains(retryCtx.Err.Error(), "429") || strings.Contains(retryCtx.Err.Error(), "timeout") || strings.Contains(retryCtx.Err.Error(), "rate limit") ||
						strings.Contains(retryCtx.Err.Error(), "Too Many Requests"),
				}
			},
		},
	})
	return agent
}
