package main

import (
	"encoding/json"
	"os"
)

// Config 配置文件结构
type Config struct {
	WebhookKey      string   `json:"webhook_key"`      // 企业微信机器人 Key
	CheckInterval   int      `json:"check_interval"`   // 检查间隔（秒）
	StateFile       string   `json:"state_file"`       // 状态文件路径
	Interfaces      []string `json:"interfaces"`       // 手动指定监控的网卡，为空则自动发现
	ExcludePatterns []string `json:"exclude_patterns"` // 排除网卡名的正则列表
	NotifyOnStartup bool     `json:"notify_on_startup"` // 首次启动是否发送通知
	Host            string   `json:"host"`                // 自定义主机名，为空则使用系统主机名
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
