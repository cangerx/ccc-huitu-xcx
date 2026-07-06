package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/provider"
)

func TestAIProviderCreateRejectsSensitiveConfigJSON(t *testing.T) {
	db := aiProviderServiceDB(t)
	svc := NewAIProviderService(db, nil)
	err := svc.Create(AIProviderInput{
		Name:        "OpenAI",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelOfficial,
		BaseURL:     "https://api.ai-xcx.localprod.com",
		ConfigJSON:  `{"headers":{"Authorization":"Bearer sk-test"}}`,
		Enabled:     true,
	})
	if !errors.Is(err, ErrAIProviderConfigSensitive) {
		t.Fatalf("expected sensitive config error, got %v", err)
	}
}

func TestAIProviderCreateRejectsInvalidConfigJSON(t *testing.T) {
	db := aiProviderServiceDB(t)
	svc := NewAIProviderService(db, nil)
	err := svc.Create(AIProviderInput{
		Name:        "Broken",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelOfficial,
		BaseURL:     "https://api.ai-xcx.localprod.com",
		ConfigJSON:  `{"resultPath":`,
		Enabled:     true,
	})
	if err == nil || !strings.Contains(err.Error(), "不是合法JSON") {
		t.Fatalf("expected invalid config json error, got %v", err)
	}
	if errors.Is(err, ErrAIProviderConfigSensitive) {
		t.Fatalf("invalid json should not be reported as sensitive config: %v", err)
	}
}

func TestAIProviderCreateAllowsNonSensitiveConfigJSON(t *testing.T) {
	db := aiProviderServiceDB(t)
	svc := NewAIProviderService(db, nil)
	if err := svc.Create(AIProviderInput{
		Name:        "HTTP",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelRelay,
		BaseURL:     "https://api.ai-xcx.localprod.com",
		ConfigJSON:  `{"requestMode":"openai_chat","resultPath":"choices.0.message.content","headers":{"X-Provider":"demo"}}`,
		Enabled:     true,
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	var provider model.AIProvider
	if err := db.First(&provider).Error; err != nil {
		t.Fatal(err)
	}
	if provider.ConfigJSON == "" {
		t.Fatalf("config json was not saved")
	}
}

func TestAIProviderCreateRejectsInvalidRuntimeConfig(t *testing.T) {
	db := aiProviderServiceDB(t)
	svc := NewAIProviderService(db, nil)
	for _, tt := range []struct {
		name     string
		input    AIProviderInput
		expected string
	}{
		{
			name: "missing base url",
			input: AIProviderInput{
				Name:        "No URL",
				Capability:  model.TaskTypeTextGen,
				ChannelType: model.ChannelOfficial,
				Enabled:     true,
			},
			expected: "baseURL不能为空",
		},
		{
			name: "invalid base url",
			input: AIProviderInput{
				Name:        "Bad URL",
				Capability:  model.TaskTypeTextGen,
				ChannelType: model.ChannelOfficial,
				BaseURL:     "ftp://api.ai-xcx.localprod.com",
				Enabled:     true,
			},
			expected: "baseURL仅支持HTTP/HTTPS",
		},
		{
			name: "invalid capability",
			input: AIProviderInput{
				Name:        "Bad Capability",
				Capability:  "unknown",
				ChannelType: model.ChannelOfficial,
				BaseURL:     "https://api.ai-xcx.localprod.com",
				Enabled:     true,
			},
			expected: "capability无效",
		},
		{
			name: "invalid channel type",
			input: AIProviderInput{
				Name:        "Bad Channel",
				Capability:  model.TaskTypeTextGen,
				ChannelType: "direct",
				BaseURL:     "https://api.ai-xcx.localprod.com",
				Enabled:     true,
			},
			expected: "channelType无效",
		},
		{
			name: "invalid timeout and rate limit",
			input: AIProviderInput{
				Name:         "Bad Runtime",
				Capability:   model.TaskTypeTextGen,
				ChannelType:  model.ChannelOfficial,
				BaseURL:      "https://api.ai-xcx.localprod.com",
				TimeoutMS:    500,
				RateLimitQPS: -1,
				Enabled:      true,
			},
			expected: "timeoutMs必须在1000到120000之间",
		},
		{
			name: "invalid secret ref",
			input: AIProviderInput{
				Name:        "Bad Secret Ref",
				Capability:  model.TaskTypeTextGen,
				ChannelType: model.ChannelOfficial,
				BaseURL:     "https://api.ai-xcx.localprod.com",
				SecretRef:   "AI_PROVIDER_KEY",
				Enabled:     true,
			},
			expected: "secretRef仅支持env:变量名格式",
		},
		{
			name: "invalid secret ref env name",
			input: AIProviderInput{
				Name:        "Bad Secret Env",
				Capability:  model.TaskTypeTextGen,
				ChannelType: model.ChannelOfficial,
				BaseURL:     "https://api.ai-xcx.localprod.com",
				SecretRef:   "env:bad-key",
				Enabled:     true,
			},
			expected: "secretRef的env变量名只能包含大写字母",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.Create(tt.input)
			if err == nil || !strings.Contains(err.Error(), tt.expected) {
				t.Fatalf("Create() expected %q, got %v", tt.expected, err)
			}
		})
	}
}

func TestAIProviderCreateAllowsMockWithoutBaseURL(t *testing.T) {
	db := aiProviderServiceDB(t)
	svc := NewAIProviderService(db, nil)
	if err := svc.Create(AIProviderInput{
		Name:        "Mock",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelMock,
		Enabled:     true,
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
}

func TestAIProviderUpdateKeepsExistingAPIKeyWhenEmpty(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "test-provider-secret")
	db := aiProviderServiceDB(t)
	svc := NewAIProviderService(db, nil)
	if err := svc.Create(AIProviderInput{
		Name:        "HTTP",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelRelay,
		BaseURL:     "https://api.ai-xcx.localprod.com",
		APIKey:      "sk-original",
		Enabled:     true,
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	var provider model.AIProvider
	if err := db.First(&provider).Error; err != nil {
		t.Fatal(err)
	}
	stored := provider.APIKey
	if stored == "" || stored == "sk-original" {
		t.Fatalf("api key was not encrypted: %q", stored)
	}
	if err := svc.Update(AIProviderInput{
		ID:          provider.ID,
		Name:        "HTTP Updated",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelRelay,
		BaseURL:     "https://api.ai-xcx.localprod.com",
		APIKey:      "",
		Enabled:     true,
	}); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	var updated model.AIProvider
	if err := db.First(&updated, provider.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updated.APIKey != stored {
		t.Fatalf("empty update api key should keep existing secret")
	}
}

func TestAIProviderUpdateRejectsInvalidRuntimeConfig(t *testing.T) {
	db := aiProviderServiceDB(t)
	svc := NewAIProviderService(db, nil)
	if err := svc.Create(AIProviderInput{
		Name:        "HTTP",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelRelay,
		BaseURL:     "https://api.ai-xcx.localprod.com",
		Enabled:     true,
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	var provider model.AIProvider
	if err := db.First(&provider).Error; err != nil {
		t.Fatal(err)
	}
	err := svc.Update(AIProviderInput{
		ID:           provider.ID,
		Name:         "HTTP",
		Capability:   model.TaskTypeTextGen,
		ChannelType:  model.ChannelRelay,
		BaseURL:      "https://api.ai-xcx.localprod.com",
		RateLimitQPS: 1001,
		Enabled:      true,
	})
	if err == nil || !strings.Contains(err.Error(), "rateLimitQps必须在0到1000之间") {
		t.Fatalf("Update() expected rateLimitQps error, got %v", err)
	}
}

func TestAIProviderTestProviderStoresLastTestAt(t *testing.T) {
	db := aiProviderServiceDB(t)
	svc := NewAIProviderService(db, func(model.AIProvider) provider.AIProvider {
		return fakeProbeProvider{}
	})
	if err := db.Create(&model.AIProvider{
		Name:        "HTTP",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelRelay,
		BaseURL:     "https://api.ai-xcx.localprod.com",
		Enabled:     true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	result, err := svc.TestProvider(1)
	if err != nil {
		t.Fatalf("TestProvider() error = %v", err)
	}
	if result == nil || !result.Success {
		t.Fatalf("expected successful result, got %+v", result)
	}
	var updated model.AIProvider
	if err := db.First(&updated, 1).Error; err != nil {
		t.Fatal(err)
	}
	if updated.LastTestAt == nil {
		t.Fatalf("last_test_at was not stored")
	}
}

func TestAIProviderProbeImageProviderUsesReferenceAssetAndBusinessParams(t *testing.T) {
	db := aiProviderServiceDB(t)
	fake := &captureProbeProvider{}
	svc := NewAIProviderService(db, func(model.AIProvider) provider.AIProvider {
		return fake
	})
	if err := db.Create(&model.AIProvider{
		Name:        "Image",
		Capability:  model.TaskTypeImageGen,
		ChannelType: model.ChannelRelay,
		BaseURL:     "https://api.ai-xcx.localprod.com",
		Enabled:     true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	result, err := svc.TestProvider(1)
	if err != nil {
		t.Fatalf("TestProvider() error = %v", err)
	}
	if result == nil || !result.Success {
		t.Fatalf("expected successful result, got %+v", result)
	}
	if fake.params.TaskType != model.TaskTypeImageGen || len(fake.params.Assets) != 1 {
		t.Fatalf("probe image params missing reference asset: %+v", fake.params)
	}
	if fake.params.Assets[0].AssetType != model.AssetTypeImage || !strings.HasPrefix(fake.params.Assets[0].URL, "data:image/png;base64,") {
		t.Fatalf("probe asset invalid: %+v", fake.params.Assets)
	}
	if fake.params.Extra["ratio"] != "1:1" || fake.params.Extra["quality"] != "standard" || fake.params.Extra["imageCount"] != 1 {
		t.Fatalf("probe business params missing: %+v", fake.params.Extra)
	}
	if result.ProbeMode != ProviderProbeModeImageReference || result.ResultURL != "https://cdn.example.com/probe.png" {
		t.Fatalf("unexpected probe result: %+v", result)
	}
}

func TestAIProviderProbeImageSingleDoesNotAttachReferenceAsset(t *testing.T) {
	db := aiProviderServiceDB(t)
	fake := &captureProbeProvider{}
	svc := NewAIProviderService(db, func(model.AIProvider) provider.AIProvider {
		return fake
	})
	if err := db.Create(&model.AIProvider{
		Name:        "Image",
		Capability:  model.TaskTypeImageGen,
		ChannelType: model.ChannelRelay,
		BaseURL:     "https://api.ai-xcx.localprod.com",
		Enabled:     true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	result, err := svc.TestProviderWithMode(1, ProviderProbeModeImageSingle)
	if err != nil {
		t.Fatalf("TestProviderWithMode() error = %v", err)
	}
	if result == nil || !result.Success || result.ProbeMode != ProviderProbeModeImageSingle {
		t.Fatalf("expected image single result, got %+v", result)
	}
	if fake.params.TaskType != model.TaskTypeImageGen || len(fake.params.Assets) != 0 {
		t.Fatalf("single image probe should not attach reference asset: %+v", fake.params)
	}
	if fake.params.Extra["ratio"] != "1:1" || fake.params.Extra["imageCount"] != 1 {
		t.Fatalf("single image probe business params missing: %+v", fake.params.Extra)
	}
}

func TestAIProviderProbeTextModeOverridesCapabilityForConnectivity(t *testing.T) {
	db := aiProviderServiceDB(t)
	fake := &captureProbeProvider{}
	svc := NewAIProviderService(db, func(model.AIProvider) provider.AIProvider {
		return fake
	})
	if err := db.Create(&model.AIProvider{
		Name:        "Image",
		Capability:  model.TaskTypeImageGen,
		ChannelType: model.ChannelRelay,
		BaseURL:     "https://api.ai-xcx.localprod.com",
		Enabled:     true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	result, err := svc.TestProviderWithMode(1, ProviderProbeModeText)
	if err != nil {
		t.Fatalf("TestProviderWithMode() error = %v", err)
	}
	if result == nil || !result.Success || result.ProbeMode != ProviderProbeModeText {
		t.Fatalf("expected text probe result, got %+v", result)
	}
	if fake.params.TaskType != model.TaskTypeTextGen || len(fake.params.Assets) != 0 {
		t.Fatalf("text probe should use text task without assets: %+v", fake.params)
	}
}

func TestAIProviderListModelsUsesSavedSecretWhenEditing(t *testing.T) {
	t.Setenv("AI_PROVIDER_SECRET", "test-provider-secret")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/models" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer sk-original" {
			t.Fatalf("unexpected auth header: %s", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "gpt-4.1-mini", "name": "GPT 4.1 Mini"},
			},
		})
	}))
	defer server.Close()

	db := aiProviderServiceDB(t)
	svc := NewAIProviderService(db, nil)
	if err := svc.Create(AIProviderInput{
		Name:        "HTTP",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelRelay,
		BaseURL:     server.URL,
		APIKey:      "sk-original",
		Enabled:     true,
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	var saved model.AIProvider
	if err := db.First(&saved).Error; err != nil {
		t.Fatal(err)
	}
	models, err := svc.ListModels(AIProviderInput{
		ID:          saved.ID,
		Name:        "HTTP",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelRelay,
		BaseURL:     server.URL,
		APIKey:      "",
		Enabled:     true,
	})
	if err != nil {
		t.Fatalf("ListModels() error = %v", err)
	}
	if len(models) != 1 || models[0].ID != "gpt-4.1-mini" {
		t.Fatalf("unexpected models: %+v", models)
	}
}

func TestAIProviderHealthCheckEnabledProvidersSweepsEnabledOnly(t *testing.T) {
	db := aiProviderServiceDB(t)
	if err := db.Create(&[]model.AIProvider{
		{ID: 1, Name: "Good", Capability: model.TaskTypeTextGen, ChannelType: model.ChannelRelay, BaseURL: "https://good.ai-xcx.localprod.com", Enabled: true},
		{ID: 2, Name: "Bad", Capability: model.TaskTypeImageGen, ChannelType: model.ChannelRelay, BaseURL: "https://bad.ai-xcx.localprod.com", Enabled: true},
		{ID: 3, Name: "Disabled", Capability: model.TaskTypeVideoGen, ChannelType: model.ChannelRelay, BaseURL: "https://disabled.ai-xcx.localprod.com", Enabled: true},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.AIProvider{}).Where("id = ?", 3).Update("enabled", false).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewAIProviderService(db, func(cfg model.AIProvider) provider.AIProvider {
		if cfg.ID == 2 {
			return fakeProbeProvider{status: "failed"}
		}
		return fakeProbeProvider{status: "succeeded"}
	})

	result, err := svc.HealthCheckEnabledProviders()
	if err != nil {
		t.Fatalf("HealthCheckEnabledProviders() error = %v", err)
	}
	if result.Checked != 2 || result.Succeeded != 1 || result.Failed != 1 {
		t.Fatalf("unexpected sweep result: %+v", result)
	}
	if len(result.FailedProviders) != 1 || result.FailedProviders[0] != "Bad" {
		t.Fatalf("unexpected failed providers: %+v", result.FailedProviders)
	}

	var good model.AIProvider
	if err := db.First(&good, 1).Error; err != nil {
		t.Fatal(err)
	}
	if good.HealthStatus != model.HealthHealthy || good.LastHealthCheck == nil {
		t.Fatalf("good provider health not updated: %+v", good)
	}
	var bad model.AIProvider
	if err := db.First(&bad, 2).Error; err != nil {
		t.Fatal(err)
	}
	if bad.HealthStatus != model.HealthDown || bad.LastHealthCheck == nil {
		t.Fatalf("bad provider health not updated: %+v", bad)
	}
	var disabled model.AIProvider
	if err := db.First(&disabled, 3).Error; err != nil {
		t.Fatal(err)
	}
	if disabled.LastHealthCheck != nil {
		t.Fatalf("disabled provider should not be checked: %+v", disabled)
	}
}

func TestAIProviderCommerceSuiteReadinessFailsWithoutRealProviders(t *testing.T) {
	db := aiProviderServiceDB(t)
	svc := NewAIProviderService(db, nil)

	report, err := svc.CommerceSuiteReadiness(config.StorageConfig{Driver: "local"})
	if err != nil {
		t.Fatalf("CommerceSuiteReadiness() error = %v", err)
	}
	if report.Ready || report.Status != CheckStatusFail {
		t.Fatalf("expected failed readiness, got %+v", report)
	}
	if !hasCommerceReadinessStatus(report, "text_provider", CheckStatusFail) ||
		!hasCommerceReadinessStatus(report, "image_provider", CheckStatusFail) ||
		!hasCommerceReadinessStatus(report, "image_storage", CheckStatusFail) {
		t.Fatalf("expected missing provider failures, got %+v", report.Items)
	}
}

func TestAIProviderCommerceSuiteReadinessOKWithTestedRealProvidersAndObjectStorage(t *testing.T) {
	db := aiProviderServiceDB(t)
	now := time.Now()
	if err := db.Create(&[]model.AIProvider{
		{
			Name:            "Vision Text",
			Capability:      model.TaskTypeTextGen,
			ChannelType:     model.ChannelRelay,
			BaseURL:         "https://api.ai-xcx.localprod.com",
			ModelName:       "gpt-4o-mini",
			Enabled:         true,
			HealthStatus:    model.HealthHealthy,
			LastTestAt:      &now,
			LastHealthCheck: &now,
		},
		{
			Name:            "OpenAI Image",
			Capability:      model.TaskTypeImageGen,
			ChannelType:     model.ChannelOfficial,
			BaseURL:         "https://api.openai.com/v1",
			ModelName:       "gpt-image-2",
			ConfigJSON:      `{"modelProfile":"openai_gpt_image_2"}`,
			Enabled:         true,
			HealthStatus:    model.HealthHealthy,
			LastTestAt:      &now,
			LastHealthCheck: &now,
		},
	}).Error; err != nil {
		t.Fatal(err)
	}

	report, err := NewAIProviderService(db, nil).CommerceSuiteReadiness(productionObjectStorageConfig())
	if err != nil {
		t.Fatalf("CommerceSuiteReadiness() error = %v", err)
	}
	if !report.Ready || report.Status != CheckStatusOK {
		t.Fatalf("expected ok readiness, got %+v", report)
	}
	if report.EnabledTextCount != 1 || report.EnabledImageCount != 1 || report.EnabledMockCount != 0 {
		t.Fatalf("unexpected counts: %+v", report)
	}
	if len(report.EnabledImageModels) != 1 || !strings.Contains(report.EnabledImageModels[0], "gpt-image-2") {
		t.Fatalf("unexpected image models: %+v", report.EnabledImageModels)
	}
	if !hasCommerceReadinessStatus(report, "image_storage", CheckStatusOK) {
		t.Fatalf("expected object storage ok, got %+v", report.Items)
	}
}

func TestAIProviderCommerceSuiteReadinessWarnsForMockAndLocalStorage(t *testing.T) {
	db := aiProviderServiceDB(t)
	now := time.Now()
	if err := db.Create(&[]model.AIProvider{
		{
			Name:            "Vision Text",
			Capability:      model.TaskTypeTextGen,
			ChannelType:     model.ChannelRelay,
			BaseURL:         "https://api.ai-xcx.localprod.com",
			Enabled:         true,
			HealthStatus:    model.HealthHealthy,
			LastTestAt:      &now,
			LastHealthCheck: &now,
		},
		{
			Name:            "xAI Image",
			Capability:      model.TaskTypeImageGen,
			ChannelType:     model.ChannelOfficial,
			BaseURL:         "https://api.x.ai/v1",
			ModelName:       "grok-imagine-image-quality",
			ConfigJSON:      `{"modelProfile":"xai_grok_imagine_image_quality"}`,
			Enabled:         true,
			HealthStatus:    model.HealthHealthy,
			LastTestAt:      &now,
			LastHealthCheck: &now,
		},
		{
			Name:        "Mock Image",
			Capability:  model.TaskTypeImageGen,
			ChannelType: model.ChannelMock,
			Enabled:     true,
		},
	}).Error; err != nil {
		t.Fatal(err)
	}

	report, err := NewAIProviderService(db, nil).CommerceSuiteReadiness(config.StorageConfig{
		Driver:    "local",
		PublicURL: "https://dev-ai-xcx.localprod.com/uploads",
	})
	if err != nil {
		t.Fatalf("CommerceSuiteReadiness() error = %v", err)
	}
	if report.Ready || report.Status != CheckStatusWarn {
		t.Fatalf("expected warning readiness, got %+v", report)
	}
	if report.EnabledMockCount != 1 {
		t.Fatalf("expected enabled mock count, got %+v", report)
	}
	if !hasCommerceReadinessStatus(report, "mock_disabled", CheckStatusWarn) ||
		!hasCommerceReadinessStatus(report, "image_storage", CheckStatusWarn) {
		t.Fatalf("expected mock and local storage warnings, got %+v", report.Items)
	}
}

func TestAIProviderCommerceSuiteReadinessUsesDynamicStorageSettings(t *testing.T) {
	db := aiProviderServiceDB(t)
	now := time.Now()
	if err := db.Create(&[]model.AIProvider{
		{
			Name:            "Vision Text",
			Capability:      model.TaskTypeTextGen,
			ChannelType:     model.ChannelRelay,
			BaseURL:         "https://api.ai-xcx.localprod.com",
			Enabled:         true,
			HealthStatus:    model.HealthHealthy,
			LastTestAt:      &now,
			LastHealthCheck: &now,
		},
		{
			Name:            "OpenAI Image",
			Capability:      model.TaskTypeImageGen,
			ChannelType:     model.ChannelOfficial,
			BaseURL:         "https://api.openai.com/v1",
			ModelName:       "gpt-image-2",
			ConfigJSON:      `{"modelProfile":"openai_gpt_image_2"}`,
			Enabled:         true,
			HealthStatus:    model.HealthHealthy,
			LastTestAt:      &now,
			LastHealthCheck: &now,
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	setting := NewSettingService(db)
	if err := setting.Save(SettingGroupSystem, productionSystemSetting{
		StorageDriver:                 "s3",
		StoragePublicURL:              "https://cdn.ai-xcx.localprod.com/media",
		StorageEndpoint:               "https://s3.ai-xcx.localprod.com",
		StorageBucket:                 "media",
		StorageRegion:                 "us-east-1",
		StorageAccessKey:              "AKIDLOCALPROD",
		StorageSecretKey:              "secret-key",
		StoragePresignExpiresSeconds:  900,
		StorageLifecycleEnabled:       true,
		StorageLifecycleRetentionDays: 30,
	}, 1, "tester"); err != nil {
		t.Fatal(err)
	}

	report, err := NewAIProviderService(db, nil).CommerceSuiteReadinessWithSettings(config.StorageConfig{Driver: "local"}, setting)
	if err != nil {
		t.Fatalf("CommerceSuiteReadinessWithSettings() error = %v", err)
	}
	if !report.Ready || report.Status != CheckStatusOK {
		t.Fatalf("expected dynamic object storage readiness, got %+v", report)
	}
	if !hasCommerceReadinessStatus(report, "image_storage", CheckStatusOK) {
		t.Fatalf("expected dynamic storage ok, got %+v", report.Items)
	}
}

func TestAIProviderRecordCallSanitizesSensitiveErrorMessage(t *testing.T) {
	db := aiProviderServiceDB(t)
	svc := NewAIProviderService(db, nil)
	if err := db.Create(&model.AIProvider{
		Name:        "HTTP",
		Capability:  model.TaskTypeTextGen,
		ChannelType: model.ChannelRelay,
		Enabled:     true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := svc.RecordCall(ProviderCallLogInput{
		ProviderID:   1,
		ChannelType:  model.ChannelRelay,
		Success:      false,
		ErrorCode:    "submit_error",
		ErrorMessage: `{"error":{"message":"bad key sk-abcdefghijklmnopqrstuvwxyz","authorization":"Bearer very-secret-token"}}`,
	}); err != nil {
		t.Fatalf("RecordCall() error = %v", err)
	}
	var log model.ProviderCallLog
	if err := db.First(&log).Error; err != nil {
		t.Fatal(err)
	}
	if strings.Contains(log.ErrorMessage, "sk-abcdefghijklmnopqrstuvwxyz") ||
		strings.Contains(log.ErrorMessage, "very-secret-token") {
		t.Fatalf("error message was not sanitized: %s", log.ErrorMessage)
	}
	if !strings.Contains(log.ErrorMessage, "***") {
		t.Fatalf("sanitized marker missing: %s", log.ErrorMessage)
	}
}

func TestAIProviderProbeRecordsProviderErrorCode(t *testing.T) {
	db := aiProviderServiceDB(t)
	if err := db.Create(&model.AIProvider{
		ID:           1,
		Name:         "Mapped Error",
		Capability:   model.TaskTypeTextGen,
		ChannelType:  model.ChannelRelay,
		Enabled:      true,
		HealthStatus: model.HealthHealthy,
	}).Error; err != nil {
		t.Fatal(err)
	}
	svc := NewAIProviderService(db, func(model.AIProvider) provider.AIProvider {
		return fakeProbeProvider{status: "failed", errorCode: "quota_exceeded"}
	})

	_, err := svc.TestProvider(1)
	if err == nil || !strings.Contains(err.Error(), "provider failed") {
		t.Fatalf("expected provider failure, got %v", err)
	}
	var log model.ProviderCallLog
	if err := db.First(&log).Error; err != nil {
		t.Fatal(err)
	}
	if log.ErrorCode != "quota_exceeded" {
		t.Fatalf("error code = %q, want quota_exceeded", log.ErrorCode)
	}
}

func TestAIProviderRecordCallUsesRecentWindowForFailRate(t *testing.T) {
	db := aiProviderServiceDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	svc := NewAIProviderService(db, nil)
	svc.now = func() time.Time { return now }
	if err := db.Create(&model.AIProvider{
		ID:             1,
		Name:           "HTTP",
		Capability:     model.TaskTypeTextGen,
		ChannelType:    model.ChannelRelay,
		Enabled:        true,
		HealthStatus:   model.HealthDown,
		RecentFailRate: 1,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.ProviderCallLog{
		{ProviderID: 1, Success: false, CreatedAt: now.Add(-25 * time.Hour)},
		{ProviderID: 1, Success: false, CreatedAt: now.Add(-26 * time.Hour)},
	}).Error; err != nil {
		t.Fatal(err)
	}

	if err := svc.RecordCall(ProviderCallLogInput{ProviderID: 1, ChannelType: model.ChannelRelay, Success: true}); err != nil {
		t.Fatalf("RecordCall() error = %v", err)
	}

	var provider model.AIProvider
	if err := db.First(&provider, 1).Error; err != nil {
		t.Fatal(err)
	}
	if provider.RecentFailRate != 0 {
		t.Fatalf("recent fail rate = %v, want 0 from recent window only", provider.RecentFailRate)
	}
	if provider.HealthStatus != model.HealthHealthy {
		t.Fatalf("health status = %s, want healthy", provider.HealthStatus)
	}
}

func TestAIProviderRecordCallLimitsFailRateWindowToLatestCalls(t *testing.T) {
	db := aiProviderServiceDB(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	svc := NewAIProviderService(db, nil)
	svc.now = func() time.Time { return now }
	if err := db.Create(&model.AIProvider{
		ID:           1,
		Name:         "HTTP",
		Capability:   model.TaskTypeTextGen,
		ChannelType:  model.ChannelRelay,
		Enabled:      true,
		HealthStatus: model.HealthHealthy,
	}).Error; err != nil {
		t.Fatal(err)
	}
	oldRecentLogs := make([]model.ProviderCallLog, 0, 10)
	for i := 0; i < 10; i++ {
		oldRecentLogs = append(oldRecentLogs, model.ProviderCallLog{
			ProviderID: 1,
			Success:    false,
			CreatedAt:  now.Add(-time.Duration(i+1) * time.Hour),
		})
	}
	if err := db.Create(&oldRecentLogs).Error; err != nil {
		t.Fatal(err)
	}
	svc.now = func() time.Time { return now.Add(time.Minute) }
	for i := 0; i < AIProviderFailRateLimit; i++ {
		if err := svc.RecordCall(ProviderCallLogInput{ProviderID: 1, ChannelType: model.ChannelRelay, Success: true}); err != nil {
			t.Fatalf("RecordCall() #%d error = %v", i+1, err)
		}
	}

	var provider model.AIProvider
	if err := db.First(&provider, 1).Error; err != nil {
		t.Fatal(err)
	}
	if provider.RecentFailRate != 0 {
		t.Fatalf("recent fail rate = %v, want 0 from latest %d calls", provider.RecentFailRate, AIProviderFailRateLimit)
	}
	if provider.HealthStatus != model.HealthHealthy {
		t.Fatalf("health status = %s, want healthy", provider.HealthStatus)
	}
}

func TestSanitizeProviderErrorMasksBearerTokens(t *testing.T) {
	message := sanitizeProviderError("request failed with Bearer very-secret-token-value")
	if strings.Contains(message, "very-secret-token-value") || !strings.Contains(message, "Bearer ***") {
		t.Fatalf("bearer token was not sanitized: %s", message)
	}
}

func aiProviderServiceDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.AIProvider{}, &model.ProviderCallLog{}, &model.SystemSetting{}, &model.SystemSettingAudit{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func hasCommerceReadinessStatus(report *CommerceSuiteReadinessReport, key string, status string) bool {
	for _, item := range report.Items {
		if item.Key == key && item.Status == status {
			return true
		}
	}
	return false
}

type fakeProbeProvider struct {
	status    string
	errorCode string
}

func (fakeProbeProvider) Name() string {
	return "fake"
}

func (fakeProbeProvider) Submit(context.Context, provider.TaskParams) (string, error) {
	return "fake-task", nil
}

func (p fakeProbeProvider) QueryResult(context.Context, string) (provider.TaskResult, error) {
	status := p.status
	if status == "" {
		status = "succeeded"
	}
	if status == "failed" {
		return provider.TaskResult{Status: status, ErrorCode: p.errorCode, ErrorMsg: fmt.Sprintf("%s provider failed", p.Name())}, nil
	}
	return provider.TaskResult{Status: status, Text: "ok"}, nil
}

type captureProbeProvider struct {
	params provider.TaskParams
}

func (p *captureProbeProvider) Name() string {
	return "capture"
}

func (p *captureProbeProvider) Submit(_ context.Context, params provider.TaskParams) (string, error) {
	p.params = params
	return "capture-task", nil
}

func (p *captureProbeProvider) QueryResult(context.Context, string) (provider.TaskResult, error) {
	return provider.TaskResult{Status: "succeeded", ResultURL: "https://cdn.example.com/probe.png"}, nil
}
