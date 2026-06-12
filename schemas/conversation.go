package schemas

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel 定义了共有的字段
type BaseModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// 自动在创建记录前生成 UUID
func (m *BaseModel) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		m.ID = id
	}
	return nil
}

// 工具调用里type: function的基本类型
type FunctionCallModel struct {
	Name      string `gorm:"type:varchar(128);not null;index" json:"name"`
	Arguments string `gorm:"type:text;not null" json:"arguments"`
}

type ToolCallModel struct {
	ProviderID string `gorm:"type:varchar(128);not null;uniqueIndex:idx_msg_provider_tool_call" json:"provider_tool_call_id"`
	Type       string `gorm:"type:varchar(32);not null;default:'function'" json:"type"` // function
	FunctionCallModel
}

// conversations 表
type Conversation struct {
	BaseModel
	Title string `gorm:"type:varchar(255);not null;default:'New Chat'" json:"title"`

	/* Preload */
	Messages []Message `gorm:"foreignKey:ConversationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"messages,omitempty"`
}

// messages 表
type Message struct {
	BaseModel
	ConversationID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"conversation_id"`
	ProviderToolCallID *string    `gorm:"type:varchar(128);index" json:"provider_tool_call_id,omitempty"` // 关联工具调用ID，只有当角色为tool时才有值
	Role               string     `gorm:"type:varchar(32);not null;index" json:"role"`                    // user / assistant / tool / system
	Content            string     `gorm:"type:text;not null" json:"content"`
	ParentMessageID    *uuid.UUID `gorm:"type:uuid;index" json:"parent_message_id,omitempty"`

	/* Preload */
	Conversation *Conversation `gorm:"foreignKey:ConversationID;references:ID" json:"conversation,omitempty"`
	// 自引用：当前消息的父消息

	ParentMessage *Message `gorm:"foreignKey:ParentMessageID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"parent_message,omitempty"`

	// 一个父消息可以有多个子消息
	ChildMessages []Message `gorm:"foreignKey:ParentMessageID;references:ID" json:"child_messages,omitempty"`

	// assistant 消息可以包含多个工具调用
	ToolCalls []ToolCall `gorm:"foreignKey:AssistantMessageID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"tool_calls,omitempty"`
}

// tool_calls 表
type ToolCall struct {
	BaseModel
	ToolCallModel
	AssistantMessageID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_msg_provider_tool_call" json:"message_id"`

	/* Preload */
	Message *Message `gorm:"foreignKey:AssistantMessageID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"message,omitempty"`
}
