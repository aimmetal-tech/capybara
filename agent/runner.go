package agent

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/aimmetal-tech/capybara/db"
	"github.com/aimmetal-tech/capybara/models"
	"github.com/aimmetal-tech/capybara/utils"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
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
	sessionID, err := uuid.NewV7()
	if err != nil {
		log.Fatalf("generate uuid failed: %v", err)
	}
	// 自动迁移
	if err := db.AutoMigrate(&models.Session{}, &models.Message{}); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}

	// 新建会话记录
	session := &models.Session{ID: sessionID.String(), Title: "New Session"}
	// 插入数据
	result := db.Create(session)
	if result.Error != nil {
		log.Fatalf("create session table failed: %v", result.Error)
	}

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
		// 将用户输入保存到数据库
		db.Create(&models.Message{
			SessionID: sessionID.String(),
			Role:      "user",
			Content:   line,
		})

		// 从指定的sessionID加载历史对话记录，构造成history
		var history []*schema.Message
		var messages []models.Message
		db.Where("session_id = ?", sessionID.String()).Order("id ASC").Find(&messages)
		for _, msg := range messages {
			history = append(history, &schema.Message{
				Role:    schema.RoleType(msg.Role),
				Content: msg.Content,
			})
		}

		// 运行Runner，获取事件迭代器
		events := runner.Run(ctx, history)
		// 迭代事件并打印，并保留结果
		result, err := utils.StreamAndCollect(events)
		if err != nil {
			log.Fatalf("StreamAndCollect failed: %v", err)
		}
		// 将Agent回复保存到数据库
		db.Create(&models.Message{
			SessionID: sessionID.String(),
			Role:      "assistant",
			Content:   result.AssistantText,
		})
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("scanner failed: %v", err)
	}
}
