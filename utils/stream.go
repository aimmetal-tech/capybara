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
		if !ok {
			break
		}
		if event.Err != nil {
			return PrintResult{}, event.Err
		}
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}

		sr := event.Output.MessageOutput.MessageStream
		printStreamAndWrite(sr, &buf)

	}
	return PrintResult{
		AssistantText: buf.String(),
		InterruptInfo: nil,
	}, nil
}

// 打印并写入buf
func printStreamAndWrite(sr *schema.StreamReader[*schema.Message], buf *strings.Builder) {
	defer sr.Close()

	for {
		message, err := sr.Recv()
		if err == io.EOF {
			fmt.Print("\n")
			return
		}
		if err != nil {
			log.Fatalf("recv failed: %v", err)
		}
		fmt.Print(message.Content)
		buf.WriteString(message.Content)
	}
}
