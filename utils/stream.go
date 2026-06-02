package utils

import (
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
)

type PrintResult struct {
	AssistantText string
	InterruptInfo *adk.InterruptInfo
}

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
		reportStream(sr, &buf)

	}
	return PrintResult{
		AssistantText: buf.String(),
		InterruptInfo: nil,
	}, nil
}

func reportStream(sr *schema.StreamReader[*schema.Message], buf *strings.Builder) {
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
