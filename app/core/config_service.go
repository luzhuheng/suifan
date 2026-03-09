package core

import (
	"anime-rss-downloader/app/models"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

const DefaultConfigFile = "config.json"

// ConfigService 管理应用程序配置
type ConfigService struct {
	configPath string
	config     *models.Config
	mu         sync.RWMutex
}

// NewConfigService 创建一个新的 ConfigService
func NewConfigService(path string) *ConfigService {
	if path == "" {
		path = DefaultConfigFile
	}
	return &ConfigService{
		configPath: path,
		config: &models.Config{
			DownloadPath:           `D:\AnimeDownload`, // 默认值
			MaxConcurrentDownloads: 0,
			OpenBrowserOnStartup:   true,
			AutoCheckUpdate:        true,
		},
	}
}

// Load 从文件读取配置
func (s *ConfigService) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 如果文件不存在，使用默认值并尝试保存
	if _, err := os.Stat(s.configPath); os.IsNotExist(err) {
		return s.save()
	}

	file, err := os.Open(s.configPath)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(s.config); err != nil {
		return err
	}
	return nil
}

// Save 将当前配置写入文件
func (s *ConfigService) Save(config *models.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config = config
	return s.save()
}

// 内部保存方法（假设已持有锁）
func (s *ConfigService) save() error {
	// 确保目录存在
	dir := filepath.Dir(s.configPath)
	if dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	file, err := os.Create(s.configPath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(s.config)
}

// GetConfig 返回当前配置的副本
func (s *ConfigService) GetConfig() *models.Config {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 返回副本以确保调用者的线程安全
	config := *s.config
	return &config
}
