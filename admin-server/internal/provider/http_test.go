package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-xcx-admin/internal/model"
)

func TestHTTPProviderSynchronousResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/tasks" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected auth header: %s", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"status": "succeeded",
				"text":   "ok text",
			},
		})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{Name: "http", BaseURL: server.URL, APIKey: "test-key"})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeTextGen, Prompt: "hello"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.Status != "succeeded" || result.Text != "ok text" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderAsyncQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/tasks":
			_ = json.NewEncoder(w).Encode(map[string]any{"providerTaskId": "remote-1", "status": "processing"})
		case r.Method == http.MethodGet && r.URL.Path == "/tasks/remote-1":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "completed", "resultUrl": "https://cdn.local/out.png"})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{Name: "http", BaseURL: server.URL})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeImageGen, Prompt: "hello"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	if providerTaskID != "remote-1" {
		t.Fatalf("providerTaskID = %s", providerTaskID)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.Status != "succeeded" || result.ResultURL != "https://cdn.local/out.png" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderOpenAIChatMode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/chat/completions" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["model"] != "gpt-compatible" {
			t.Fatalf("unexpected model: %#v", body["model"])
		}
		messages, ok := body["messages"].([]any)
		if !ok || len(messages) != 2 {
			t.Fatalf("unexpected messages: %#v", body["messages"])
		}
		userMessage, ok := messages[1].(map[string]any)
		if !ok || userMessage["content"] != "hello" {
			t.Fatalf("unexpected text-only user message: %#v", messages[1])
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected auth header: %s", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "chatcmpl-1",
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": "openai text"}},
			},
		})
	}))
	defer server.Close()

	cfg := `{"requestMode":"openai_chat","submitPath":"/chat/completions","systemPrompt":"You are concise.","maxTokens":128,"temperature":0.2}`
	p := NewHTTPProvider(model.AIProvider{
		Name:       "openai-compatible",
		BaseURL:    server.URL,
		APIKey:     "test-key",
		ModelName:  "gpt-compatible",
		ConfigJSON: cfg,
	})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeTextGen, Prompt: "hello"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.Status != "succeeded" || result.Text != "openai text" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderOpenAIChatModeWithImageAssets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/chat/completions" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		messages, ok := body["messages"].([]any)
		if !ok || len(messages) != 1 {
			t.Fatalf("unexpected messages: %#v", body["messages"])
		}
		userMessage, ok := messages[0].(map[string]any)
		if !ok || userMessage["role"] != "user" {
			t.Fatalf("unexpected user message: %#v", messages[0])
		}
		content, ok := userMessage["content"].([]any)
		if !ok || len(content) != 3 {
			t.Fatalf("unexpected multimodal content: %#v", userMessage["content"])
		}
		textPart, ok := content[0].(map[string]any)
		if !ok || textPart["type"] != "text" || textPart["text"] != "识别产品卖点" {
			t.Fatalf("unexpected text part: %#v", content[0])
		}
		imagePart, ok := content[1].(map[string]any)
		if !ok || imagePart["type"] != "image_url" {
			t.Fatalf("unexpected image part: %#v", content[1])
		}
		imageURL, ok := imagePart["image_url"].(map[string]any)
		if !ok || imageURL["url"] != "https://cdn.example.com/product-1.png" {
			t.Fatalf("unexpected image url: %#v", imagePart["image_url"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "chatcmpl-vision",
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": "产品名称：便携收纳盒"}},
			},
		})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "openai-compatible-vision",
		BaseURL:    server.URL,
		ModelName:  "vision-compatible",
		ConfigJSON: `{"requestMode":"openai_chat","submitPath":"/chat/completions"}`,
	})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{
		TaskType: model.TaskTypeTextGen,
		Prompt:   "识别产品卖点",
		Assets: []TaskAsset{
			{URL: "https://cdn.example.com/product-1.png", AssetType: model.AssetTypeImage},
			{URL: "https://cdn.example.com/product-2.png", AssetType: model.AssetTypeImage},
			{URL: "https://cdn.example.com/readme.txt", AssetType: model.AssetTypeText},
		},
	})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.Status != "succeeded" || result.Text != "产品名称：便携收纳盒" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderOpenAIImageMode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/images/generations" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected auth header: %s", got)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["model"] != "gpt-image-1" {
			t.Fatalf("unexpected model: %#v", body["model"])
		}
		if body["prompt"] != "red product photo" {
			t.Fatalf("unexpected prompt: %#v", body["prompt"])
		}
		if body["size"] != "1024x1024" || body["quality"] != "high" || body["n"] != float64(1) {
			t.Fatalf("unexpected image options: %#v", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"url": "https://cdn.example.com/generated.png"},
			},
		})
	}))
	defer server.Close()

	cfg := `{"requestMode":"openai_image","imageSize":"1024x1024","imageQuality":"high","imageCount":1}`
	p := NewHTTPProvider(model.AIProvider{
		Name:       "openai-image",
		BaseURL:    server.URL,
		APIKey:     "test-key",
		ModelName:  "gpt-image-1",
		ConfigJSON: cfg,
	})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeImageGen, Prompt: "red product photo"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.Status != "succeeded" || result.ResultURL != "https://cdn.example.com/generated.png" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderOpenAIGPTImage2Profile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/images/generations" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		for key, want := range map[string]any{
			"model":              "gpt-image-2",
			"size":               "1024x1024",
			"quality":            "medium",
			"output_format":      "webp",
			"output_compression": float64(85),
			"background":         "auto",
			"moderation":         "auto",
			"n":                  float64(1),
		} {
			if body[key] != want {
				t.Fatalf("%s = %#v, want %#v; body=%#v", key, body[key], want, body)
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"b64_json": "aW1hZ2U="}}})
	}))
	defer server.Close()

	compression := 85
	cfg := `{"modelProfile":"openai_gpt_image_2","imageSize":"1024x1024","imageQuality":"medium","imageFormat":"webp","outputCompression":85}`
	p := NewHTTPProvider(model.AIProvider{
		Name:       "openai-gpt-image-2",
		BaseURL:    server.URL,
		ModelName:  "gpt-image-2",
		ConfigJSON: cfg,
	})
	p.cfg.OutputCompression = &compression
	providerTaskID, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeImageGen, Prompt: "poster"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.Status != "succeeded" || result.ResultURL != "data:image/png;base64,aW1hZ2U=" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderOpenAIGPTImage2MapsBusinessImageParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["size"] != "1024x1280" || body["quality"] != "high" {
			t.Fatalf("business params not mapped for OpenAI: %#v", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"url": "https://cdn.example.com/openai.png"}}})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "openai-gpt-image-2",
		BaseURL:    server.URL,
		ModelName:  "gpt-image-2",
		ConfigJSON: `{"modelProfile":"openai_gpt_image_2"}`,
	})
	_, err := p.Submit(context.Background(), TaskParams{
		TaskType: model.TaskTypeImageGen,
		Prompt:   "poster",
		Extra:    map[string]any{"ratio": "4:5", "quality": "hd"},
	})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
}

func TestHTTPProviderXAIImagineProfile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/images/generations" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["model"] != "grok-imagine-image-quality" || body["aspect_ratio"] != "16:9" || body["resolution"] != "2k" || body["response_format"] != "url" {
			t.Fatalf("unexpected xAI body: %#v", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"url": "https://x.ai/image.png"}}})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "xai",
		BaseURL:    server.URL,
		ModelName:  "grok-imagine-image-quality",
		ConfigJSON: `{"modelProfile":"xai_grok_imagine_image_quality","aspectRatio":"16:9","resolution":"2k","imageFormat":"url"}`,
	})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeImageGen, Prompt: "landscape"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.ResultURL != "https://x.ai/image.png" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderXAIImagineMapsBusinessImageParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["aspect_ratio"] != "9:16" || body["resolution"] != "2k" {
			t.Fatalf("business params not mapped for xAI: %#v", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"url": "https://x.ai/business.png"}}})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "xai",
		BaseURL:    server.URL,
		ModelName:  "grok-imagine-image-quality",
		ConfigJSON: `{"modelProfile":"xai_grok_imagine_image_quality"}`,
	})
	_, err := p.Submit(context.Background(), TaskParams{
		TaskType: model.TaskTypeImageGen,
		Prompt:   "portrait",
		Extra:    map[string]any{"ratio": "9:16", "quality": "premium"},
	})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
}

func TestHTTPProviderOpenAIGPTImage2EditUsesMultipart(t *testing.T) {
	imageServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("fake image"))
	}))
	defer imageServer.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/images/edits" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			t.Fatal(err)
		}
		if r.FormValue("model") != "gpt-image-2" || r.FormValue("prompt") != "edit product" {
			t.Fatalf("unexpected openai edit form: %#v", r.MultipartForm.Value)
		}
		if len(r.MultipartForm.File["image[]"]) != 1 {
			t.Fatalf("expected one image[] file, got %#v", r.MultipartForm.File)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"b64_json": "b3BlbmFp"}}})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "openai-gpt-image-2",
		BaseURL:    server.URL,
		ModelName:  "gpt-image-2",
		ConfigJSON: `{"modelProfile":"openai_gpt_image_2","imageSize":"1024x1024"}`,
	})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{
		TaskType: model.TaskTypeImageGen,
		Prompt:   "edit product",
		Assets:   []TaskAsset{{URL: imageServer.URL + "/source.png", AssetType: model.AssetTypeImage}},
	})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.ResultURL != "data:image/png;base64,b3BlbmFp" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderStepFunImageEditProfile(t *testing.T) {
	imageServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("fake image"))
	}))
	defer imageServer.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/images/edits":
			if r.Method != http.MethodPost {
				t.Fatalf("unexpected method: %s", r.Method)
			}
			if err := r.ParseMultipartForm(4 << 20); err != nil {
				t.Fatal(err)
			}
			if r.FormValue("model") != "step-image-edit-2" || r.FormValue("size") != "1024x1024" {
				t.Fatalf("unexpected stepfun form: %#v", r.MultipartForm.Value)
			}
			if len(r.MultipartForm.File["image"]) != 1 {
				t.Fatalf("expected one image file, got %#v", r.MultipartForm.File)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"b64_json": "c3RlcA=="}}})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "stepfun",
		BaseURL:    server.URL,
		ModelName:  "step-image-edit-2",
		ConfigJSON: `{"modelProfile":"stepfun_step_image_edit_2","imageSize":"1024x1024"}`,
	})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{
		TaskType: model.TaskTypeImageGen,
		Prompt:   "edit",
		Assets:   []TaskAsset{{URL: imageServer.URL + "/source.png", AssetType: model.AssetTypeImage}},
	})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.ResultURL != "data:image/png;base64,c3RlcA==" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderStepFunImageGenerationProfile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/images/generations" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["model"] != "step-image-edit-2" || body["size"] != "1024x1024" || body["response_format"] != "b64_json" {
			t.Fatalf("unexpected stepfun generation body: %#v", body)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"b64_json": "c3RlcC1nZW4="}}})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "stepfun",
		BaseURL:    server.URL,
		ModelName:  "step-image-edit-2",
		ConfigJSON: `{"modelProfile":"stepfun_step_image_edit_2","imageSize":"1024x1024"}`,
	})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{
		TaskType: model.TaskTypeImageGen,
		Prompt:   "generate",
	})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.ResultURL != "data:image/png;base64,c3RlcC1nZW4=" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderStepFunMapsBusinessRatioToSupportedSize(t *testing.T) {
	imageServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("fake image"))
	}))
	defer imageServer.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			t.Fatal(err)
		}
		if r.FormValue("size") != "896x1184" {
			t.Fatalf("business ratio not mapped for StepFun: %#v", r.MultipartForm.Value)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"b64_json": "c3RlcA=="}}})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "stepfun",
		BaseURL:    server.URL,
		ModelName:  "step-image-edit-2",
		ConfigJSON: `{"modelProfile":"stepfun_step_image_edit_2"}`,
	})
	_, err := p.Submit(context.Background(), TaskParams{
		TaskType: model.TaskTypeImageGen,
		Prompt:   "edit",
		Extra:    map[string]any{"ratio": "4:5"},
		Assets:   []TaskAsset{{URL: imageServer.URL + "/source.png", AssetType: model.AssetTypeImage}},
	})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
}

func TestHTTPProviderOpenAIImageModeBase64Result(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"b64_json": "aW1hZ2UtYnl0ZXM="},
			},
		})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "openai-image-b64",
		BaseURL:    server.URL,
		ModelName:  "gpt-image-1",
		ConfigJSON: `{"requestMode":"openai_image","imageFormat":"b64_json"}`,
	})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeImageGen, Prompt: "logo"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.Status != "succeeded" || result.ResultURL != "data:image/png;base64,aW1hZ2UtYnl0ZXM=" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderOpenAIImageModeMultipleResults(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"url": "https://cdn.example.com/one.png"},
				{"url": "https://cdn.example.com/two.png"},
			},
		})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "openai-image-multi",
		BaseURL:    server.URL,
		ModelName:  "gpt-image-1",
		ConfigJSON: `{"requestMode":"openai_image","imageCount":2}`,
	})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeImageGen, Prompt: "suite"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.Status != "succeeded" || result.ResultURL != "https://cdn.example.com/one.png" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if len(result.ResultURLs) != 2 || result.ResultURLs[1] != "https://cdn.example.com/two.png" {
		t.Fatalf("unexpected result urls: %+v", result.ResultURLs)
	}
}

func TestHTTPProviderGenericResultURLs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":     "completed",
			"resultUrls": []string{"https://cdn.example.com/a.png", "https://cdn.example.com/b.png"},
		})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{Name: "generic-multi", BaseURL: server.URL})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeImageGen, Prompt: "suite"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.Status != "succeeded" || result.ResultURL != "https://cdn.example.com/a.png" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if len(result.ResultURLs) != 2 || result.ResultURLs[1] != "https://cdn.example.com/b.png" {
		t.Fatalf("unexpected result urls: %+v", result.ResultURLs)
	}
}

func TestHTTPProviderListModelsOpenAICompatible(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/models" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected auth header: %s", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "gpt-4.1-mini", "name": "GPT 4.1 Mini"},
				{"id": "gpt-image-1"},
			},
		})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{Name: "openai-compatible", BaseURL: server.URL, APIKey: "test-key"})
	models, err := p.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels() error = %v", err)
	}
	if len(models) != 2 {
		t.Fatalf("models count = %d, want 2: %+v", len(models), models)
	}
	if models[0].ID != "gpt-4.1-mini" || models[0].Name != "GPT 4.1 Mini" {
		t.Fatalf("unexpected first model: %+v", models[0])
	}
	if models[1].ID != "gpt-image-1" || models[1].Name != "gpt-image-1" {
		t.Fatalf("unexpected second model: %+v", models[1])
	}
}

func TestHTTPProviderListModelsCustomPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/model-list" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"payload": map[string]any{
				"items": []map[string]any{
					{"code": "vendor-text", "title": "Vendor Text", "capability": "text_gen"},
				},
			},
		})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "vendor",
		BaseURL:    server.URL,
		ConfigJSON: `{"modelsPath":"/v1/model-list","modelsDataPath":"payload.items","modelIdPath":"code","modelNamePath":"title"}`,
	})
	models, err := p.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels() error = %v", err)
	}
	if len(models) != 1 || models[0].ID != "vendor-text" || models[0].Name != "Vendor Text" || models[0].Capability != "text_gen" {
		t.Fatalf("unexpected models: %+v", models)
	}
}

func TestHTTPProviderCustomResultPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"payload": map[string]any{
				"answer": "mapped text",
			},
		})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "mapped",
		BaseURL:    server.URL,
		ConfigJSON: `{"resultPath":"payload.answer"}`,
	})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeTextGen, Prompt: "hello"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.Status != "succeeded" || result.Text != "mapped text" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderCustomErrorCodePath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"payload": map[string]any{
				"state": "error",
				"error": map[string]any{
					"code":    "quota_exceeded",
					"message": "quota exhausted",
				},
			},
		})
	}))
	defer server.Close()

	p := NewHTTPProvider(model.AIProvider{
		Name:       "mapped-error",
		BaseURL:    server.URL,
		ConfigJSON: `{"statusPath":"payload.state","errorCodePath":"payload.error.code","errorPath":"payload.error.message"}`,
	})
	providerTaskID, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeTextGen, Prompt: "hello"})
	if err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	result, err := p.QueryResult(context.Background(), providerTaskID)
	if err != nil {
		t.Fatalf("QueryResult() error = %v", err)
	}
	if result.Status != "failed" || result.ErrorCode != "quota_exceeded" || result.ErrorMsg != "quota exhausted" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestHTTPProviderRequiresBaseURL(t *testing.T) {
	p := NewHTTPProvider(model.AIProvider{Name: "broken"})
	if _, err := p.Submit(context.Background(), TaskParams{TaskType: model.TaskTypeImageGen}); err == nil {
		t.Fatal("Submit() expected missing base URL error")
	}
}
