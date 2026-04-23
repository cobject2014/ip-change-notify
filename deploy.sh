#!/bin/bash
set -e

if [ "$EUID" -ne 0 ]; then
    echo "请使用 root 权限运行: sudo ./deploy.sh"
    exit 1
fi

if ! command -v go &> /dev/null; then
    echo "错误: 未找到 Go，请先安装 Go (https://golang.org/dl/)"
    exit 1
fi

echo "正在编译 ip-change-notify..."
cd "$(dirname "$0")"
go build -ldflags="-s -w" -o ip-change-notify .

echo "安装二进制文件..."
install -Dm755 ip-change-notify /usr/local/bin/ip-change-notify

echo "创建配置与数据目录..."
mkdir -p /etc/ip-change-notify
mkdir -p /var/lib/ip-change-notify

if [ ! -f /etc/ip-change-notify/config.json ]; then
    echo "写入默认配置..."
    cat > /etc/ip-change-notify/config.json <<'EOF'
{
  "webhook_key": "YOUR_WEBHOOK_KEY_HERE",
  "check_interval": 60,
  "state_file": "/var/lib/ip-change-notify/state.json",
  "interfaces": [],
  "exclude_patterns": [
    "^lo$",
    "^docker0$",
    "^br-",
    "^veth",
    "^flannel",
    "^cni",
    "^cali",
    "^tun",
    "^kube-ipvs",
    "^virbr"
  ],
  "notify_on_startup": true
}
EOF
    chmod 600 /etc/ip-change-notify/config.json
    echo "默认配置已写入 /etc/ip-change-notify/config.json"
else
    echo "配置文件已存在，跳过写入"
fi

echo "安装 systemd 服务..."
cat > /etc/systemd/system/ip-change-notify.service <<'EOF'
[Unit]
Description=IP Change Notify Service
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/ip-change-notify /etc/ip-change-notify/config.json
Restart=on-failure
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable ip-change-notify.service

echo ""
echo "=========================================="
echo "部署完成"
echo "=========================================="
echo "1. 编辑配置文件填入企业微信机器人 Key:"
echo "   sudo vim /etc/ip-change-notify/config.json"
echo ""
echo "2. 启动服务:"
echo "   sudo systemctl start ip-change-notify"
echo ""
echo "3. 查看状态:"
echo "   sudo systemctl status ip-change-notify"
echo ""
echo "4. 查看实时日志:"
echo "   sudo journalctl -u ip-change-notify -f"
echo "=========================================="
