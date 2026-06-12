package agent

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/aimmetal-tech/capybara/db"
	"github.com/aimmetal-tech/capybara/schemas"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// 传入instruction并运行Agent
//
// instruction是Agent的system prompt
func Run(ctx context.Context, instruction string) {
	// 创建Agent
	deepAgent := createDeepAgent(ctx, instruction)
	// 根据Agent创建Runner（Agent执行入口）
	runner := adk.NewRunner(
		ctx,
		adk.RunnerConfig{
			Agent:           deepAgent,
			EnableStreaming: true,
		},
	)

	// 新建数据库连接
	db := db.NewDBConn()
	// 自动迁移
	if err := db.AutoMigrate(&schemas.Conversation{}, &schemas.Message{}, &schemas.ToolCall{}); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}

	// 新建会话记录，并获取conversationID
	conv := schemas.Conversation{Title: "New Chat"}
	result := db.Create(&conv)
	if result.Error != nil {
		log.Fatalf("create conversation failed: %v", result.Error)
	}
	conversationID := conv.ID
	// 首条消息无父消息ID，为根消息
	var parentMessageID *uuid.UUID = nil

	scanner := bufio.NewScanner(os.Stdin)
	finished := false
	// 进入循环对话
	for {
		line := readUserInput(scanner, &finished)
		if finished {
			break
		}
		// 将用户输入保存到数据库
		message := schemas.Message{
			ConversationID:  conversationID,
			Role:            string(schema.User),
			Content:         line,
			ParentMessageID: parentMessageID,
		}
		if err := db.Create(&message).Error; err != nil {
			log.Fatalf("create user message failed: %v", err)
		}
		parentMessageID = &message.ID

		// 从指定的conversationID加载历史对话记录，构造成history
		history, err := loadMessageHistory(db, conversationID, message.ID)
		if err != nil {
			log.Fatalf("load message history failed: %v", err)
		}

		// 运行Runner，获取事件迭代器
		events := runner.Run(ctx, history)
		// 新建流式会话
		session, err := NewStreamSession(db, conversationID, parentMessageID, events)
		if err != nil {
			log.Fatalf("New Stream Session failed: %v", err)
		}
		if err := session.Stream(); err != nil {
			log.Fatalf("Session Streaming Error: %v", err)
		}
		parentMessageID = session.ParentMessageID
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("scanner failed: %v", err)
	}
}

// 读取用户输入
//
// 当用户不输入直接回车时结束
func readUserInput(scanner *bufio.Scanner, finished *bool) string {
	_, _ = fmt.Fprint(os.Stdout, "you> ")
	if !scanner.Scan() {
		*finished = true
	}
	line := strings.TrimSpace(scanner.Text())
	if line == "" {
		*finished = true
	}
	return line
}

// 加载历史对话
func loadMessageHistory(db *gorm.DB, conversationID uuid.UUID, leafMessageID uuid.UUID) ([]*schema.Message, error) {
	if leafMessageID == uuid.Nil {
		return []*schema.Message{}, nil
	}

	// message树，用于存放历史消息
	var messageTree []schemas.Message
	// 从当前的信息开始寻找父消息
	currentID := leafMessageID
	// 用于检查消息是否访问（每条消息的ID是唯一的）
	//
	// 避免出现死环一直遍历
	visited := make(map[uuid.UUID]bool)

	for {
		if visited[currentID] {
			return nil, fmt.Errorf("message parent chain contains cycle at %s", currentID)
		}
		visited[currentID] = true

		// 从数据库读取message
		//
		// conversationID和messageID相同的message
		//
		// Preload和当前messageID对应的ToolCalls
		var msg schemas.Message
		if err := db.Preload("ToolCalls").Where("id = ? AND conversation_id = ?", currentID, conversationID).First(&msg).Error; err != nil {
			return nil, fmt.Errorf("load message %s: %w", currentID, err)
		}

		messageTree = append(messageTree, msg)

		// 若父消息的ID为空，说明加载完成
		if msg.ParentMessageID == nil {
			break
		}

		currentID = *msg.ParentMessageID
	}

	// 现在 chain 是从叶子到根，需要反转
	for i, j := 0, len(messageTree)-1; i < j; i, j = i+1, j-1 {
		messageTree[i], messageTree[j] = messageTree[j], messageTree[i]
	}

	history := make([]*schema.Message, 0, len(messageTree))
	for _, msg := range messageTree {
		history = append(history, toEinoSchemaMessage(msg))
	}

	return history, nil
}

// 将数据库的Message转成Eino框架的Message
func toEinoSchemaMessage(msg schemas.Message) *schema.Message {
	switch msg.Role {
	case "user":
		return &schema.Message{
			Role:    schema.User,
			Content: msg.Content,
		}
	case "assistant":
		einoMessage := &schema.Message{
			Role:    schema.Assistant,
			Content: msg.Content,
		}
		if len(msg.ToolCalls) > 0 {
			// 转成eino的tool_call
			einoToolCalls := []schema.ToolCall{}
			for index, toolCall := range msg.ToolCalls {
				providerID := toolCall.ProviderID
				name := toolCall.FunctionCallModel.Name
				args := toolCall.FunctionCallModel.Arguments
				einoToolCall := schema.ToolCall{
					Index: &index,
					ID:    providerID,
					Function: schema.FunctionCall{
						Name:      name,
						Arguments: args,
					},
				}
				einoToolCalls = append(einoToolCalls, einoToolCall)
			}
			einoMessage.ToolCalls = einoToolCalls
		}
		return einoMessage
	case "tool":
		toolCallID := msg.ProviderToolCallID
		if toolCallID != nil {
			return &schema.Message{
				Role:       schema.Tool,
				Content:    msg.Content,
				ToolCallID: *toolCallID,
			}
		}
	}
	return &schema.Message{
		Role:    schema.RoleType(msg.Role),
		Content: msg.Content,
	}
}
