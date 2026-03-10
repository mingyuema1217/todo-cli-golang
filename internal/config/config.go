package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	DataPath string `json:"data_path"`
}

var Default = Config{
	DataPath: "data/todos.json",
}

// Load 从 ~/.todo/config.json 读取配置
// 如果文件不存在，返回默认配置
func Load() (Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return Default, err
	}
	filePath := filepath.Join(homeDir, ".todo", "config.json")
	jsonData, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return Default, nil
		}
		return Default, err
	}
	var config Config
	if err = json.Unmarshal(jsonData, &config); err != nil {
		return Default, err
	}
	return config, nil
}
