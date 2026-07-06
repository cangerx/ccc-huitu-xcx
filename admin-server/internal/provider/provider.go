package provider

import "context"

// TaskParams 提交给服务商的统一参数。不同 capability 用到的字段不同，
// 具体 Provider 实现自行从中取需要的字段。
type TaskParams struct {
	TaskType string         // text_gen/image_gen/video_gen/tts
	Prompt   string         // 主输入（文案描述/绘画提示词/配音文本等）
	Extra    map[string]any // 其他可选参数
	Assets   []TaskAsset    // 参考图/源文件，由 worker 从任务素材解析
}

// TaskResult 服务商返回的结果
type TaskResult struct {
	Status     string   // processing / succeeded / failed
	ResultURL  string   // 成功时的结果地址（图片/视频/音频URL；文案类可放文本或临时URL）
	ResultURLs []string // 多图/套图任务的结果地址列表
	Text       string   // 文案类直接返回的文本内容
	ErrorCode  string
	ErrorMsg   string
}

type ModelInfo struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Capability string `json:"capability,omitempty"`
}

type TaskAsset struct {
	ID        uint   `json:"id"`
	AssetType string `json:"assetType"`
	URL       string `json:"url"`
	Title     string `json:"title,omitempty"`
}

// AIProvider 屏蔽底层各服务商差异的统一接口。
// 新增服务商（官方/国产/海外/中转）只需实现这个接口，业务逻辑与路由无需改动。
type AIProvider interface {
	// Name 返回该 Provider 的标识（对应 ai_providers.name），用于日志和路由决策
	Name() string

	// Submit 提交任务，返回服务商侧的任务ID。同步返回结果的服务商可直接在此完成，
	// 把结果编码进 providerTaskID 或由 QueryResult 立即返回。
	Submit(ctx context.Context, params TaskParams) (providerTaskID string, err error)

	// QueryResult 轮询查询任务结果。worker 会重复调用直到 succeeded/failed。
	QueryResult(ctx context.Context, providerTaskID string) (TaskResult, error)
}

type ModelLister interface {
	ListModels(ctx context.Context) ([]ModelInfo, error)
}
