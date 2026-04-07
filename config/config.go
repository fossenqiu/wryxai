package config

import (
	"os"
	"sync"

	"gopkg.in/yaml.v3"
)

type ServerConfig struct {
	IP       string `yaml:"ip"`
	Port     int    `yaml:"port"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
}

// AImodelConfig 定义了单个AI模型的配置
type AImodelConfig struct {
Model string `yaml:"model"`
Key   string `yaml:"key"`
URL   string `yaml:"url"`
// 可以添加更多字段，如 MaxTokens, Temperature 等
}

type LogConfig struct {
	LogLevel string `yaml:"level"`
	LogPath  string `yaml:"path"`
}

type AppConfig struct {
	Server      ServerConfig    `yaml:"server"`
	Database    DatabaseConfig  `yaml:"database"`
	AIModels map[string]AImodelConfig `yaml:"aimodels"` // map 以支持多个模型
	Logging     LogConfig       `yaml:"log"`

}

var (
	appConfig *AppConfig
	once      sync.Once
	lock      sync.RWMutex
)

func LoadConfig(configPath string) error {
	var err error
	once.Do(func() {
		file, errOpen := os.Open(configPath)
		if errOpen != nil {
			err = errOpen
			return
		}
		defer file.Close()

		decoder := yaml.NewDecoder(file)
		config := &AppConfig{}
		if decodeErr := decoder.Decode(config); decodeErr != nil {
			err = decodeErr
			return
		}

		lock.Lock()
		appConfig = config
		lock.Unlock()
	})

	return err
}

// GetConfig 获取当前配置的只读副本
func GetConfig() *AppConfig {
	lock.RLock()
	defer lock.RUnlock()
	return appConfig
}