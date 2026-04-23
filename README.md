# IP Change Notify

监控 Linux 服务器内网 IP 变化，并通过**企业微信群机器人**自动通知。

## 特性

- **Go 纯标准库编写**，单二进制文件，无外部依赖，天然跨平台
- **智能网卡识别**：自动排除 Docker / Kubernetes / 虚拟网卡，支持自定义正则过滤
- **状态持久化**：IP 状态保存到本地，服务重启不会误报
- **多场景通知**：服务首次启动、IP 变动、网卡上下线均可推送
- **Systemd 一键部署**：自带部署脚本，自动配置开机自启

## 快速开始

```bash
# 1. 进入项目目录
cd ip-change-notify

# 2. 一键部署（需要 root 权限，会自动编译安装）
sudo ./deploy.sh

# 3. 修改配置，填入企业微信机器人 Key
sudo vim /etc/ip-change-notify/config.json

# 4. 启动服务
sudo systemctl start ip-change-notify
```

## 配置说明

配置文件路径：`/etc/ip-change-notify/config.json`

| 字段 | 类型 | 说明 |
|------|------|------|
| `webhook_key` | string | 企业微信群机器人 Webhook Key（必填） |
| `check_interval` | int | 检查间隔，单位秒，默认 60 |
| `state_file` | string | IP 状态持久化文件路径 |
| `interfaces` | []string | **手动指定**要监控的网卡名，留空则自动发现 |
| `exclude_patterns` | []string | 自动排除网卡名的正则表达式列表 |
| `notify_on_startup` | bool | 首次启动/状态文件不存在时，是否发送当前 IP 通知 |

### 默认排除的虚拟网卡规则

```text
^lo$        # 回环
^docker0$   # Docker 默认桥接
^br-        # Docker 自定义网络桥接
^veth       # Docker veth 对端
^flannel    # K8s Flannel
^cni        # CNI 虚拟网卡
^cali       # Calico
^tun        # TUN/TAP 设备
^kube-ipvs  # K8s IPVS
^virbr      # KVM/libvirt 桥接
```

如果你想**精确只监控某一张网卡**（例如 `eth0`），可以修改配置：

```json
{
  "interfaces": ["eth0"],
  "exclude_patterns": []
}
```

## 常用命令

```bash
# 查看服务状态
sudo systemctl status ip-change-notify

# 查看实时日志
sudo journalctl -u ip-change-notify -f

# 手动运行（前台调试用）
sudo /usr/local/bin/ip-change-notify /etc/ip-change-notify/config.json

# 停止/重启
sudo systemctl stop ip-change-notify
sudo systemctl restart ip-change-notify
```

## 手动编译

如果你不想用部署脚本，可以手动编译：

```bash
go build -ldflags="-s -w" -o ip-change-notify .
```

然后复制二进制文件和配置文件到目标位置即可。
