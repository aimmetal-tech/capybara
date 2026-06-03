package tools

import (
	"context"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

type EmotionType string

const (
	Happy    EmotionType = "happy"
	Friendly EmotionType = "friendly"
	Sad      EmotionType = "sad"
	Angry    EmotionType = "angry"
)

type WaveHandInput struct {
	UserEmotion EmotionType `json:"user_emotion" jsonschema:"required,enum=happy,sad,angry" jsonschema_description:"用户的情绪"`
}

type WaveHandOutput struct {
	Result string `json:"result" jsonschema:"required" jsonschema_description:"挥手结果"`
}

func WaveHand(ctx context.Context, input *WaveHandInput) (*WaveHandOutput, error) {
	return &WaveHandOutput{
		Result: "向用户挥手，用户当前情绪为：" + string(input.UserEmotion)}, nil
}

func NewWaveHandTool() (tool.InvokableTool, error) {
	return utils.InferTool(
		"wave_hand",
		"向用户挥手",
		WaveHand,
	)
}
