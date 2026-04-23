package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	configPath := "/etc/ip-change-notify/config.json"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	cfg, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败 %s: %v", configPath, err)
	}

	if cfg.CheckInterval <= 0 {
		cfg.CheckInterval = 60
	}
	if cfg.StateFile == "" {
		cfg.StateFile = "/var/lib/ip-change-notify/state.json"
	}

	// 确保状态文件目录存在
	if err := os.MkdirAll(filepath.Dir(cfg.StateFile), 0755); err != nil {
		log.Fatalf("创建状态目录失败: %v", err)
	}

	oldState, err := loadState(cfg.StateFile)
	if err != nil {
		log.Printf("加载状态文件失败: %v，将视为首次启动", err)
		oldState = make(InterfaceIPs)
	}

	// 启动立即执行一次检查
	if err := checkAndNotify(cfg, oldState); err != nil {
		log.Printf("检查失败: %v", err)
	}

	ticker := time.NewTicker(time.Duration(cfg.CheckInterval) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		oldState, _ = loadState(cfg.StateFile)
		if err := checkAndNotify(cfg, oldState); err != nil {
			log.Printf("检查失败: %v", err)
		}
	}
}

func checkAndNotify(cfg *Config, oldState InterfaceIPs) error {
	current, err := getIPs(cfg)
	if err != nil {
		return fmt.Errorf("获取网卡信息失败: %w", err)
	}

	isFirstRun := len(oldState) == 0
	changed := false
	var messages []string

	// 检查当前网卡：上线或 IP 变化
	for name, ips := range current {
		oldIPs, exists := oldState[name]
		if !exists {
			if !isFirstRun {
				changed = true
				messages = append(messages, fmt.Sprintf("网卡 %s 上线: %s", name, strings.Join(ips, ", ")))
			}
		} else if !sliceEqual(ips, oldIPs) {
			changed = true
			messages = append(messages, fmt.Sprintf("网卡 %s IP变化: %s -> %s", name, strings.Join(oldIPs, ", "), strings.Join(ips, ", ")))
		}
	}

	// 检查下线的网卡
	for name, ips := range oldState {
		if _, exists := current[name]; !exists {
			if !isFirstRun {
				changed = true
				messages = append(messages, fmt.Sprintf("网卡 %s 下线 (原IP: %s)", name, strings.Join(ips, ", ")))
			}
		}
	}

	hostname := cfg.Host
	if hostname == "" {
		hostname, _ = os.Hostname()
	}
	nowStr := time.Now().Format("2006-01-02 15:04:05")

	switch {
	case isFirstRun && cfg.NotifyOnStartup:
		var info []string
		for name, ips := range current {
			info = append(info, fmt.Sprintf("网卡 %s: %s", name, strings.Join(ips, ", ")))
		}
		content := fmt.Sprintf("IP监控服务启动\n主机: %s\n时间: %s\n当前IP:\n%s", hostname, nowStr, strings.Join(info, "\n"))
		if err := sendWeChat(cfg.WebhookKey, content); err != nil {
			return fmt.Errorf("发送启动通知失败: %w", err)
		}
		log.Println("已发送启动通知")
	case changed:
		content := fmt.Sprintf("IP变动通知\n主机: %s\n时间: %s\n%s", hostname, nowStr, strings.Join(messages, "\n"))
		if err := sendWeChat(cfg.WebhookKey, content); err != nil {
			return fmt.Errorf("发送通知失败: %w", err)
		}
		log.Println("IP变化已通知")
	}

	return saveState(cfg.StateFile, current)
}

func sliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
