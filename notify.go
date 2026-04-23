package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type wechatMessage struct {
	MsgType string `json:"msgtype"`
	Text    struct {
		Content       string   `json:"content"`
		MentionedList []string `json:"mentioned_list"`
	} `json:"text"`
}

func sendWeChat(key string, content string) error {
	if key == "" || key == "YOUR_WEBHOOK_KEY_HERE" {
		return fmt.Errorf("webhook_key 未配置")
	}

	var url string
	if strings.HasPrefix(key, "http://") || strings.HasPrefix(key, "https://") {
		url = key
	} else {
		url = fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=%s", key)
	}
	msg := wechatMessage{
		MsgType: "text",
	}
	msg.Text.Content = content
	msg.Text.MentionedList = []string{"@all"}

	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post(url, "application/json; charset=utf-8", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("企业微信 API 返回状态码 %d", resp.StatusCode)
	}
	return nil
}
