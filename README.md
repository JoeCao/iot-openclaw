# IoT OpenClaw 告警转发服务

这是一个 Go 单进程应用，用于订阅 IoT 平台的告警信息并转发到 OpenClaw。

## 功能

- 订阅 IoT 平台 AMQP 消息队列
- 只处理告警触发和告警解除消息
- 自动转发告警到 OpenClaw webhook
- 支持自动重连
- 消息确认机制（ACK）

## 配置

程序支持两种配置方式，优先级：**环境变量 > 配置文件 > 默认值**

### 方式 1：使用配置文件（推荐 Windows 用户）

复制 `config.yaml.example` 为 `config.yaml` 并填写配置：

```bash
cp config.yaml.example config.yaml
```

程序启动时会自动读取当前目录下的 `config.yaml` 文件。

### 方式 2：使用环境变量（推荐 Linux/macOS 用户）

复制 `.env.example` 为 `.env` 并填写配置：

```bash
cp .env.example .env
source .env  # Linux/macOS
```

配置项说明：

- `AMQP_HOST`: AMQP 服务器地址
- `AMQP_USERNAME`: AMQP 用户名（必填）
- `AMQP_PASSWORD`: AMQP 密码（必填）
- `AMQP_VHOST`: AMQP 虚拟主机（通常为 `/`）
- `AMQP_QUEUE`: AMQP 队列名称（必填）
- `OPENCLAW_URL`: OpenClaw webhook 地址
- `OPENCLAW_TOKEN`: OpenClaw 认证 token
- `OPENCLAW_AGENT_ID`: OpenClaw agent ID

### 配置优先级

1. **环境变量**（最高优先级）
2. **config.yaml 文件**
3. **默认值**（最低优先级）

例如：如果 `config.yaml` 中配置了 `host: "server1.com"`，但环境变量设置了 `AMQP_HOST=server2.com`，则最终使用 `server2.com`。

## 编译和运行

### 开发环境

```bash
# 安装依赖
make deps

# 运行
make run

# 或者直接运行
go run main.go
```

### 编译当前平台

```bash
make build
```

### 打包所有平台发布版本

**推荐使用 build.sh 脚本（带版本号和彩色输出）：**

```bash
make build-all
```

或者直接运行脚本：

```bash
./build.sh
```

**或者使用 Makefile 原生方式：**

```bash
make release
```

这会在 `dist/` 目录下生成：
- `iot-openclaw-macos-arm64-{version}.tar.gz` - macOS ARM64
- `iot-openclaw-windows-amd64-{version}.zip` - Windows AMD64
- `iot-openclaw-linux-amd64-{version}.tar.gz` - Linux AMD64

每个压缩包包含：
- 可执行文件
- `config.yaml` 配置文件模板
- `.env.example` 环境变量示例
- `README.md` 使用说明
- `INSTALL.txt` 安装说明（build.sh 生成）

### 生产环境部署

```bash
# 解压发布包
tar -xzf iot-openclaw-linux-amd64.tar.gz
cd iot-openclaw-linux-amd64

# 配置环境变量或修改 config.yaml
cp .env.example .env
vim .env

# 运行
./iot-openclaw
```

### Makefile 命令

```bash
make build      # 编译当前平台
make build-all  # 打包所有平台发布版本（使用 build.sh，推荐）
make release    # 打包所有平台发布版本（使用 Makefile）
make clean      # 清理构建产物
make run        # 运行应用
make deps       # 安装依赖
make help       # 显示帮助信息
```

## 告警消息格式

### 告警触发

```json
{
  "id": 2028730269552345088,
  "alarmRuleId": 1998939399240286208,
  "deviceId": 1999350157782548480,
  "deviceName": "xxOefFEBwA",
  "productKey": "onhmCWRn",
  "customerId": 1995767694397276160,
  "category": "Point",
  "level": "Level3",
  "status": "Trigger",
  "generateValue": "{\"temperature_1\":70}",
  "createTime": 1772521962904
}
```

### 告警解除

```json
{
  "id": 2028730269552345088,
  "alarmRuleId": 1998939399240286208,
  "deviceId": 1999350157782548480,
  "deviceName": "xxOefFEBwA",
  "productKey": "onhmCWRn",
  "customerId": 1995767694397276160,
  "category": "Point",
  "level": "Level3",
  "status": "AutoRelieve",
  "generateValue": "{\"temperature_1\":70}",
  "restoreValue": "{\"temperature_1\":30}",
  "createTime": 1772521963000,
  "restoreTime": 1772521998985,
  "updateTime": 1772521998996,
  "deleted": false
}
```

## 日志

应用会输出以下日志：

- `✅ Loaded config from config.yaml`: 成功加载配置文件
- `🔗 Connected to AMQP`: 连接成功
- `📡 Subscribed to queue`: 订阅队列成功
- `🚨 Alarm Trigger`: 收到告警触发（显示设备名称和产品Key）
- `✅ Alarm Relieve`: 收到告警解除（显示设备名称和产品Key）
- `✅ Alert forwarded to OpenClaw successfully`: 转发成功
- `❌ Forward to OpenClaw failed`: 转发失败
- `⚠️  Connection lost, reconnecting...`: 连接断开，正在重连

## 退出

按 `Ctrl+C` 优雅退出。
