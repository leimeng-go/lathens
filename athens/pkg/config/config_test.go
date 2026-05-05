package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLoad_DefaultConfig 测试加载默认配置
// TestLoad_DefaultConfig tests loading default configuration
func TestLoad_DefaultConfig(t *testing.T) {
	// 确保没有默认配置文件
	// Ensure no default config file exists
	if _, err := os.Stat(defaultConfigFile); err == nil {
		t.Skip("Skipping test: default config file exists")
	}

	cfg, err := Load("")
	require.NoError(t, err, "Load() should not return error")

	// 验证默认值
	// Verify default values
	assert.Equal(t, "development", cfg.GoEnv, "GoEnv should be development")
	assert.Equal(t, "go", cfg.GoBinary, "GoBinary should be go")
	assert.Equal(t, ":3000", cfg.Port, "Port should be :3000")
	assert.Equal(t, "memory", cfg.StorageType, "StorageType should be memory")
	assert.Equal(t, "debug", cfg.LogLevel, "LogLevel should be debug")
}

// TestLoad_WithConfigFile 测试从配置文件加载
// TestLoad_WithConfigFile tests loading from config file
func TestLoad_WithConfigFile(t *testing.T) {
	// 创建临时配置文件
	// Create temporary config file
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "test.toml")

	content := `
GoEnv = "production"
GoBinary = "go"
GoGetWorkers = 10
ProtocolWorkers = 30
CloudRuntime = "none"
NetworkMode = "strict"
Port = ":8080"
StorageType = "mongo"
LogLevel = "info"
Timeout = 300

[Storage]
[Storage.Mongo]
URL = "mongodb://localhost:27017/athens"
`
	require.NoError(t, os.WriteFile(configFile, []byte(content), 0644), "Failed to write config file")

	cfg, err := Load(configFile)
	require.NoError(t, err, "Load() should not return error")

	// 验证从文件加载的值
	// Verify values loaded from file
	assert.Equal(t, "production", cfg.GoEnv, "GoEnv should be production")
	assert.Equal(t, ":8080", cfg.Port, "Port should be :8080")
	assert.Equal(t, "mongo", cfg.StorageType, "StorageType should be mongo")
	assert.Equal(t, "info", cfg.LogLevel, "LogLevel should be info")
	assert.Equal(t, "mongodb://localhost:27017/athens", cfg.Storage.Mongo.URL, "Mongo.URL mismatch")
}

// TestParseConfigFile_InvalidFile 测试解析无效配置文件
// TestParseConfigFile_InvalidFile tests parsing invalid config file
func TestParseConfigFile_InvalidFile(t *testing.T) {
	// 测试不存在的文件
	// Test non-existent file
	_, err := ParseConfigFile("/nonexistent/path/config.toml")
	assert.Error(t, err, "ParseConfigFile() should return error for non-existent file")

	// 测试无效 TOML 格式
	// Test invalid TOML format
	tmpDir := t.TempDir()
	invalidFile := filepath.Join(tmpDir, "invalid.toml")
	require.NoError(t, os.WriteFile(invalidFile, []byte("invalid toml content {{"), 0644), "Failed to write invalid config file")

	_, err = ParseConfigFile(invalidFile)
	assert.Error(t, err, "ParseConfigFile() should return error for invalid TOML")
}

// TestDefaultConfig 测试默认配置值
// TestDefaultConfig tests default configuration values
func TestDefaultConfig(t *testing.T) {
	cfg := defaultConfig()

	assert.Equal(t, "go", cfg.GoBinary, "GoBinary should be go")
	assert.Equal(t, "development", cfg.GoEnv, "GoEnv should be development")
	assert.Equal(t, 10, cfg.GoGetWorkers, "GoGetWorkers should be 10")
	assert.Equal(t, 30, cfg.ProtocolWorkers, "ProtocolWorkers should be 30")
	assert.Equal(t, "debug", cfg.LogLevel, "LogLevel should be debug")
	assert.Equal(t, "plain", cfg.LogFormat, "LogFormat should be plain")
	assert.Equal(t, "none", cfg.CloudRuntime, "CloudRuntime should be none")
	assert.Equal(t, "memory", cfg.StorageType, "StorageType should be memory")
	assert.Equal(t, ":3000", cfg.Port, "Port should be :3000")
	assert.Equal(t, "strict", cfg.NetworkMode, "NetworkMode should be strict")
	assert.Equal(t, 60, cfg.ShutdownTimeout, "ShutdownTimeout should be 60")
	assert.Equal(t, 300, cfg.TimeoutConf.Timeout, "Timeout should be 300")
}

// TestEnsurePortFormat 测试端口格式处理
// TestEnsurePortFormat tests port format handling
func TestEnsurePortFormat(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"3000", ":3000"},
		{":3000", ":3000"},
		{"8080", ":8080"},
		{":8080", ":8080"},
		{"80", ":80"},
		{":80", ":80"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ensurePortFormat(tt.input)
			assert.Equal(t, tt.expected, got, "ensurePortFormat(%q) should return %q", tt.input, tt.expected)
		})
	}
}

// TestEnvList_HasKey 测试 EnvList HasKey 方法
// TestEnvList_HasKey tests EnvList HasKey method
func TestEnvList_HasKey(t *testing.T) {
	el := EnvList{"GOPROXY=direct", "GOPRIVATE=*.corp.com", "GOSUMDB=off"}

	tests := []struct {
		key      string
		expected bool
	}{
		{"GOPROXY", true},
		{"GOPRIVATE", true},
		{"GOSUMDB", true},
		{"GOFLAGS", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			got := el.HasKey(tt.key)
			assert.Equal(t, tt.expected, got, "HasKey(%q) should return %v", tt.key, tt.expected)
		})
	}
}

// TestEnvList_Add 测试 EnvList Add 方法
// TestEnvList_Add tests EnvList Add method
func TestEnvList_Add(t *testing.T) {
	el := EnvList{}

	el.Add("GOPROXY", "direct")
	assert.Len(t, el, 1, "EnvList should have 1 item")
	assert.Equal(t, "GOPROXY=direct", el[0], "First item should be GOPROXY=direct")

	el.Add("GOPRIVATE", "*.corp.com")
	assert.Len(t, el, 2, "EnvList should have 2 items")
	assert.Equal(t, "GOPRIVATE=*.corp.com", el[1], "Second item should be GOPRIVATE=*.corp.com")
}

// TestEnvList_Decode 测试 EnvList Decode 方法
// TestEnvList_Decode tests EnvList Decode method
func TestEnvList_Decode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected EnvList
	}{
		{
			name:     "single value",
			input:    "GOPROXY=direct",
			expected: EnvList{"GOPROXY=direct"},
		},
		{
			name:     "multiple values",
			input:    "GOPROXY=direct; GOPRIVATE=*.corp.com",
			expected: EnvList{"GOPROXY=direct", "GOPRIVATE=*.corp.com"},
		},
		{
			name:     "empty string",
			input:    "",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var el EnvList
			err := el.Decode(tt.input)
			require.NoError(t, err, "Decode() should not return error")
			assert.Equal(t, tt.expected, el, "Decode result should match expected")
		})
	}
}

// TestEnvList_Validate 测试 EnvList Validate 方法
// TestEnvList_Validate tests EnvList Validate method
func TestEnvList_Validate(t *testing.T) {
	tests := []struct {
		name    string
		el      EnvList
		wantErr bool
	}{
		{
			name:    "valid entries",
			el:      EnvList{"GOPROXY=direct", "GOPRIVATE=*.corp.com"},
			wantErr: false,
		},
		{
			name:    "valid with multiple equals",
			el:      EnvList{"GODEBUG=netdns=cgo"},
			wantErr: false,
		},
		{
			name:    "invalid entry without equals",
			el:      EnvList{"INVALID_VALUE"},
			wantErr: true,
		},
		{
			name:    "empty list",
			el:      EnvList{},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.el.Validate()
			if tt.wantErr {
				assert.Error(t, err, "Validate() should return error")
			} else {
				assert.NoError(t, err, "Validate() should not return error")
			}
		})
	}
}

// TestConfig_BasicAuth 测试 Config BasicAuth 方法
// TestConfig_BasicAuth tests Config BasicAuth method
func TestConfig_BasicAuth(t *testing.T) {
	tests := []struct {
		name         string
		user         string
		pass         string
		expectedUser string
		expectedPass string
		expectedOk   bool
	}{
		{
			name:         "both set",
			user:         "admin",
			pass:         "secret",
			expectedUser: "admin",
			expectedPass: "secret",
			expectedOk:   true,
		},
		{
			name:         "only user set",
			user:         "admin",
			pass:         "",
			expectedUser: "admin",
			expectedPass: "",
			expectedOk:   false,
		},
		{
			name:         "only pass set",
			user:         "",
			pass:         "secret",
			expectedUser: "",
			expectedPass: "secret",
			expectedOk:   false,
		},
		{
			name:         "neither set",
			user:         "",
			pass:         "",
			expectedUser: "",
			expectedPass: "",
			expectedOk:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				BasicAuthUser: tt.user,
				BasicAuthPass: tt.pass,
			}
			user, pass, ok := cfg.BasicAuth()
			assert.Equal(t, tt.expectedUser, user, "BasicAuth() user should match")
			assert.Equal(t, tt.expectedPass, pass, "BasicAuth() pass should match")
			assert.Equal(t, tt.expectedOk, ok, "BasicAuth() ok should match")
		})
	}
}

// TestConfig_FilterOff 测试 Config FilterOff 方法
// TestConfig_FilterOff tests Config FilterOff method
func TestConfig_FilterOff(t *testing.T) {
	tests := []struct {
		filterFile string
		expected   bool
	}{
		{"", true},
		{"filter.txt", false},
		{"/path/to/filter.conf", false},
	}

	for _, tt := range tests {
		t.Run(tt.filterFile, func(t *testing.T) {
			cfg := &Config{FilterFile: tt.filterFile}
			assert.Equal(t, tt.expected, cfg.FilterOff(), "FilterOff() should return %v", tt.expected)
		})
	}
}

// TestValidateStorage 测试存储配置验证
// TestValidateStorage tests storage configuration validation
func TestValidateStorage(t *testing.T) {
	validate := validator.New()

	tests := []struct {
		name        string
		storageType string
		storage     *Storage
		wantErr     bool
	}{
		{
			name:        "valid mongo",
			storageType: "mongo",
			storage: &Storage{
				Mongo: &MongoConfig{
					URL: "mongodb://localhost:27017/athens",
				},
			},
			wantErr: false,
		},
		{
			name:        "invalid storage type",
			storageType: "memory",
			storage:     &Storage{},
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateStorage(validate, tt.storageType, tt.storage)
			if tt.wantErr {
				assert.Error(t, err, "validateStorage() should return error")
			} else {
				assert.NoError(t, err, "validateStorage() should not return error")
			}
		})
	}
}

// TestValidateIndex 测试索引配置验证
// TestValidateIndex tests index configuration validation
func TestValidateIndex(t *testing.T) {
	validate := validator.New()

	tests := []struct {
		name      string
		indexType string
		index     *Index
		wantErr   bool
	}{
		{
			name:      "none index type",
			indexType: "none",
			index:     &Index{},
			wantErr:   false,
		},
		{
			name:      "empty index type",
			indexType: "",
			index:     &Index{},
			wantErr:   false,
		},
		{
			name:      "memory index type",
			indexType: "memory",
			index:     &Index{},
			wantErr:   false,
		},
		{
			name:      "unknown index type",
			indexType: "unknown",
			index:     &Index{},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateIndex(validate, tt.indexType, tt.index)
			if tt.wantErr {
				assert.Error(t, err, "validateIndex() should return error")
			} else {
				assert.NoError(t, err, "validateIndex() should not return error")
			}
		})
	}
}
