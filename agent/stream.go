package agent

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/aimmetal-tech/capybara/schemas"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StreamToolCallBuffer struct {
	ID         string
	Name       string
	ArgsBuffer strings.Builder
}

type Session struct {
	DB              *gorm.DB
	ConversationID  uuid.UUID
	ParentMessageID *uuid.UUID
	Events          *adk.AsyncIterator[*adk.AgentEvent]
	ContentBuffer   strings.Builder
	ToolCalls       map[int]*StreamToolCallBuffer
}

// 建立一个新的流式会话连接
func NewStreamSession(db *gorm.DB, conversationID uuid.UUID, parentMessageID *uuid.UUID, events *adk.AsyncIterator[*adk.AgentEvent]) (*Session, error) {
	return &Session{
		DB:              db,
		ConversationID:  conversationID,
		ParentMessageID: parentMessageID,
		Events:          events,
		ToolCalls:       make(map[int]*StreamToolCallBuffer),
	}, nil
}

// 打印流式信息和收集流式信息
func (s *Session) Stream() error {
	for {
		event, ok := s.Events.Next()
		// 迭代结束
		if !ok {
			break
		}
		// event中包含错误
		if event.Err != nil {
			return event.Err
		}
		// event的输出为空或者输出中的MessageOutput为空
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}

		// =====流式事件=====
		if sr := event.Output.MessageOutput.MessageStream; sr != nil {
			// flag of prompt like "[user], [assistant]"
			hasPrintedPrompt := false
			// flag of prompt: [too call %d]
			hasPrintedToolPrompt := false
			for {
				chunk, err := sr.Recv()
				if errors.Is(err, io.EOF) {
					// 若已经打印了提示符，在本次流式事件结束的时候换行
					if hasPrintedPrompt || hasPrintedToolPrompt {
						fmt.Print("\n")
					}
					// 若是assistantMessage，写入普通的助手消息
					if hasPrintedPrompt {
						assistantMessage := schemas.Message{
							ConversationID:  s.ConversationID,
							Role:            string(schema.Assistant),
							Content:         s.ContentBuffer.String(),
							ParentMessageID: s.ParentMessageID,
						}
						if err := s.DB.Create(&assistantMessage).Error; err != nil {
							return err
						}
						s.ParentMessageID = &assistantMessage.ID
						s.ContentBuffer.Reset()
					}
					// 若是工具调用，写入工具调用信息
					if hasPrintedToolPrompt {
						// 根据索引从StreamToolCallBuffer里取出ToolCall
						indexes := make([]int, 0, len(s.ToolCalls))
						for index := range s.ToolCalls {
							indexes = append(indexes, index)
						}
						sort.Ints(indexes)
						toolCalls := make([]schemas.ToolCall, 0, len(s.ToolCalls))
						for _, index := range indexes {
							streamToolCall := s.ToolCalls[index]
							if streamToolCall == nil {
								continue
							}
							if streamToolCall.ID == "" {
								return fmt.Errorf("tool call %d id is empty", index)
							}
							if streamToolCall.Name == "" {
								return fmt.Errorf("tool call %d name is empty", index)
							}

							toolCalls = append(toolCalls, schemas.ToolCall{
								ToolCallModel: schemas.ToolCallModel{
									ProviderID: streamToolCall.ID,
									FunctionCallModel: schemas.FunctionCallModel{
										Name:      streamToolCall.Name,
										Arguments: streamToolCall.ArgsBuffer.String(),
									},
								},
							})
						}

						// 往数据库里添加记录
						toolCallMessage := schemas.Message{
							ConversationID:  s.ConversationID,
							ParentMessageID: s.ParentMessageID,
							Role:            string(schema.Assistant),
							ToolCalls:       toolCalls,
						}
						if err := s.DB.Create(&toolCallMessage).Error; err != nil {
							return err
						}
						s.ParentMessageID = &toolCallMessage.ID
						s.ToolCalls = make(map[int]*StreamToolCallBuffer)
					}
					break
				}

				// 打印提示符
				if !hasPrintedPrompt {
					if chunk.Content != "" && chunk.Role == schema.Assistant {
						fmt.Print("[assistant]: ")
						hasPrintedPrompt = true
					}
				}

				// 有工具调用则记录工具调用
				if len(chunk.ToolCalls) > 0 {
					for _, einoToolCall := range chunk.ToolCalls {
						index := 0
						if einoToolCall.Index != nil {
							index = *einoToolCall.Index
						}

						streamToolCall := s.ToolCalls[index]

						if streamToolCall == nil {
							streamToolCall = &StreamToolCallBuffer{}
							s.ToolCalls[index] = streamToolCall
						}

						args := einoToolCall.Function.Arguments

						if einoToolCall.ID != "" {
							streamToolCall.ID = einoToolCall.ID
						}
						if einoToolCall.Function.Name != "" {
							streamToolCall.Name = einoToolCall.Function.Name
						}
						streamToolCall.ArgsBuffer.WriteString(args)

						if !hasPrintedToolPrompt {
							fmt.Printf("[tool call %d]: %s", index+1, einoToolCall.Function.Name)
							hasPrintedToolPrompt = true
						}
						fmt.Print(args)
					}
				}
				// 打印内容并写入内容缓冲区
				if chunk.Content != "" {
					fmt.Print(chunk.Content)
					s.ContentBuffer.WriteString(chunk.Content)
				}
			}
			continue
		}

		// =====非流式事件=====
		message := event.Output.MessageOutput.Message
		if message.Role == schema.Tool {
			fmt.Print("[tool]: ")
			fmt.Print(message.ToolName)
			fmt.Println(message.Content)

			toolMessage := schemas.Message{
				ConversationID:     s.ConversationID,
				ProviderToolCallID: &message.ToolCallID,
				Role:               string(schema.Tool),
				Content:            message.Content,
				ParentMessageID:    s.ParentMessageID,
			}
			if err := s.DB.Create(&toolMessage).Error; err != nil {
				return err
			}
			s.ParentMessageID = &toolMessage.ID
		}
	}
	return nil
}
