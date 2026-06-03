package utils

import (
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

// Agent的回复和中断信息
type PrintResult struct {
	AssistantText string
	InterruptInfo *adk.InterruptInfo
}

// 打印流式信息和收集流式信息
func StreamAndCollect(events *adk.AsyncIterator[*adk.TypedAgentEvent[*schema.Message]]) (PrintResult, error) {
	var buf strings.Builder
	for {
		event, ok := events.Next()
		// 迭代结束
		if !ok {
			break
		}
		// event中包含错误
		if event.Err != nil {
			return PrintResult{}, event.Err
		}
		// event的输出为空或者输出中的MessageOutput为空
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}

		// 如果有流式情况打印流式事件
		if sr := event.Output.MessageOutput.MessageStream; sr != nil {
			printStreamAndWrite(sr, &buf)
			continue
		}

		// 非流式事件
		message := event.Output.MessageOutput.Message
		if message.Content != "" {
			fmt.Printf("[%s] %s\n", message.Role, message.Content)
			buf.WriteString(message.Content)
		}
	}
	return PrintResult{
		AssistantText: buf.String(),
		InterruptInfo: nil,
	}, nil
}

// 打印并写入buf
func printStreamAndWrite(sr *schema.StreamReader[*schema.Message], buf *strings.Builder) {
	defer sr.Close()
	i := 0
	// 记录上一个chunk是否有reasoning内容
	prevHasReasoning := false

	for {
		message, err := sr.Recv()
		if err == io.EOF {
			fmt.Print("\n")
			return
		}
		if err != nil {
			log.Fatalf("recv failed: %v", err)
		}

		// 在开头打上标签[{role}]，如果是reasoning则打上标签[reasoning]，只打一次
		if i == 0 {
			fmt.Printf("[%s] ", message.Role)
			if message.ReasoningContent != "" {
				fmt.Printf("[reasoning] ")
			}
			i++
		}

		// 检测从推理阶段切换到内容阶段
		if prevHasReasoning && message.ReasoningContent == "" && message.Content != "" {
			// 推理结束，内容开始，加分隔符
			fmt.Print("\n---\n[content] ")
		}

		if message.Content != "" {
			fmt.Print(message.Content)
			buf.WriteString(message.Content)
		} else if message.ReasoningContent != "" {
			fmt.Print(message.ReasoningContent)
		}

		prevHasReasoning = message.ReasoningContent != ""
	}
}
