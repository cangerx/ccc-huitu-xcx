package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// MockProvider 用于打通异步流程的假 Provider：不真正调用任何第三方，
// Submit 后模拟一段处理延迟，QueryResult 在延迟内返回 processing，之后返回 succeeded。
// providerTaskID 编码为 "mock-<taskType>-<submitUnixNano>"，QueryResult 据此判断是否"处理完成"。
type MockProvider struct {
	name       string
	processDur time.Duration
	failPrompt string // 若 prompt 包含此子串则模拟失败，用于验证失败退款路径
}

func NewMockProvider(name string) *MockProvider {
	return &MockProvider{
		name:       name,
		processDur: 3 * time.Second,
		failPrompt: "__FAIL__", // 约定：prompt 含 __FAIL__ 时模拟服务商失败
	}
}

func (p *MockProvider) Name() string {
	return p.name
}

func (p *MockProvider) Submit(_ context.Context, params TaskParams) (string, error) {
	fail := "0"
	if strings.Contains(params.Prompt, p.failPrompt) {
		fail = "1"
	}
	sourceType, _ := params.Extra["sourceType"].(string)
	toolCode, _ := params.Extra["toolCode"].(string)
	count := mockOutputCount(params.Extra)
	// 编码：mock|<taskType>|<submitUnixNano>|<failFlag>|<sourceType>|<toolCode>|<count>
	id := fmt.Sprintf("mock|%s|%d|%s|%s|%s|%d", params.TaskType, time.Now().UnixNano(), fail, sourceType, toolCode, count)
	return id, nil
}

func (p *MockProvider) QueryResult(_ context.Context, providerTaskID string) (TaskResult, error) {
	parts := strings.Split(providerTaskID, "|")
	if (len(parts) < 4 || len(parts) > 7) || parts[0] != "mock" {
		return TaskResult{}, fmt.Errorf("invalid mock provider task id: %s", providerTaskID)
	}

	taskType := parts[1]
	submitNano, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return TaskResult{}, fmt.Errorf("invalid submit time in task id: %s", providerTaskID)
	}
	fail := parts[3] == "1"
	sourceType := ""
	if len(parts) == 5 {
		sourceType = parts[4]
	}
	toolCode := ""
	if len(parts) >= 6 {
		toolCode = parts[5]
	}
	count := 1
	if len(parts) >= 7 {
		if parsed, err := strconv.Atoi(parts[6]); err == nil && parsed > 0 {
			count = parsed
		}
	}

	elapsed := time.Since(time.Unix(0, submitNano))
	if elapsed < p.processDur {
		return TaskResult{Status: "processing"}, nil
	}

	if fail {
		return TaskResult{Status: "failed", ErrorMsg: "mock provider simulated failure"}, nil
	}

	// 模拟成功结果
	res := TaskResult{Status: "succeeded"}
	if taskType == "text_gen" {
		res.Text = "【Mock生成文案】这是由占位Provider生成的示例文案，用于验证异步任务全流程。"
		res.ResultURL = ""
	} else if taskType == "quality_repair" {
		if sourceType == "video" {
			res.ResultURL = fmt.Sprintf("https://mock.local/result/%s/%d.mp4", taskType, submitNano)
		} else {
			res.ResultURL = fmt.Sprintf("https://mock.local/result/%s/%d.png", taskType, submitNano)
		}
	} else if taskType == "image_gen" {
		res.ResultURL = fmt.Sprintf("https://mock.local/result/%s/%d.png", taskType, submitNano)
		if toolCode == "commerce_set" {
			res.ResultURLs = make([]string, 0, count)
			for index := 0; index < count; index++ {
				res.ResultURLs = append(res.ResultURLs, fmt.Sprintf("https://mock.local/result/%s/%d-%02d.png", taskType, submitNano, index+1))
			}
			res.ResultURL = res.ResultURLs[0]
		}
	} else if taskType == "video_gen" {
		res.ResultURL = fmt.Sprintf("https://mock.local/result/%s/%d.mp4", taskType, submitNano)
	} else if taskType == "tts" {
		res.ResultURL = fmt.Sprintf("https://mock.local/result/%s/%d.mp3", taskType, submitNano)
	} else {
		res.ResultURL = fmt.Sprintf("https://mock.local/result/%s/%d.bin", taskType, submitNano)
	}
	return res, nil
}

func mockOutputCount(extra map[string]any) int {
	for _, key := range []string{"outputCount", "imageCount", "n", "count"} {
		switch value := extra[key].(type) {
		case int:
			if value > 0 {
				return value
			}
		case int64:
			if value > 0 {
				return int(value)
			}
		case float64:
			if value > 0 {
				return int(value)
			}
		case string:
			if parsed, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && parsed > 0 {
				return parsed
			}
		}
	}
	return 1
}

func (p *MockProvider) ListModels(_ context.Context) ([]ModelInfo, error) {
	return []ModelInfo{
		{ID: "mock-text", Name: "Mock 文案模型", Capability: "text_gen"},
		{ID: "mock-image", Name: "Mock 图片模型", Capability: "image_gen"},
		{ID: "mock-video", Name: "Mock 视频模型", Capability: "video_gen"},
		{ID: "mock-tts", Name: "Mock 配音模型", Capability: "tts"},
		{ID: "mock-repair", Name: "Mock 画质修复模型", Capability: "quality_repair"},
	}, nil
}
