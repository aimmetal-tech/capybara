package agent

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/aimmetal-tech/capybara/utils"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

// 传入instruction并运行Agent
//
// instruction是Agent的system prompt
func Run(ctx context.Context, instruction string) {
	// 创建Agent
	chatAgent := CreateAgent(ctx, instruction)
	// 根据Agent创建Runner（Agent执行入口）
	runner := adk.NewRunner(
		ctx,
		adk.RunnerConfig{
			Agent:           chatAgent,
			EnableStreaming: true,
		},
	)

	// 简单历史存储，是一个长度为16的消息队列，超过16条会丢弃最早的消息
	history := make([]*schema.Message, 0, 16)

	scanner := bufio.NewScanner(os.Stdin)
	for {
		// 读取用户输入
		_, _ = fmt.Fprint(os.Stdout, "you> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			break
		}
		// 将用户输入添加到历史中
		history = append(history, schema.UserMessage(line))
		// 运行Runner，获取事件迭代器
		events := runner.Run(ctx, history)
		// 迭代事件并打印，并保留结果
		result, err := utils.StreamAndCollect(events)
		if err != nil {
			log.Fatalf("StreamAndCollect failed: %v", err)
		}
		// 将Agent的回复添加到历史中
		history = append(history, schema.AssistantMessage(result.AssistantText, nil))
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("scanner failed: %v", err)
	}
}
