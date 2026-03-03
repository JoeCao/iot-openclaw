# AMQP 服务端订阅开发指南

> **版本**: v1.1
> **更新日期**: 2026-03-02
> **目标**: 提供完整、准确的 AMQP 消息订阅接口文档，避免数据结构理解错误

---

## 📋 目录

1. [AMQP 协议概述](#1-amqp-协议概述)
2. [订阅配置流程](#2-订阅配置流程)
3. [连接参数说明](#3-连接参数说明)
4. [消息结构详解](#4-消息结构详解)
5. [消息类型与格式](#5-消息类型与格式)
6. [开发注意事项](#6-开发注意事项)
7. [完整代码示例](#7-完整代码示例)
8. [常见问题 FAQ](#8-常见问题-faq)

---

## 1. AMQP 协议概述

### 1.1 为什么使用 AMQP？

相比 MQTT 订阅模式，AMQP 具有以下优势：

| 特性 | 说明 |
|-----|------|
| **消息持久性** | 消费者离线时，消息存储在 MQ 中不丢失 |
| **流量控制** | 根据消费者处理能力动态调整消息传递速率 |
| **消息积压处理** | 重新上线后智能管理新消息与积压消息 |
| **高级路由** | 支持订阅多个产品，一个产品消息可发送到多个订阅 |
| **事务支持** | 提供事务机制，确保消息处理原子性 |

### 1.2 使用限制

| 限制项 | 说明 |
|-------|------|
| **认证超时** | 建立连接后 15 秒内必须认证成功 |
| **心跳时间** | 30-300 秒，超时后平台关闭连接 |
| **ACK 超时** | 30 秒内未收到 ACK，计为超时 |
| **消息保存** | 最多堆积 100 万条消息 |
| **保存时长** | 6 小时 |
| **订阅数量** | 一个账号最多 100 个订阅 |
| **产品关联** | 一个消费组最多关联 100 个产品 |

---

## 2. 订阅配置流程

### 步骤 1：在 IoT 平台创建订阅

1. 点击界面右上角【新增】
2. 选择关联产品（可关联多个）
3. 选择订阅消息类型

### 步骤 2：选择订阅的消息类型

| 消息类型 | 用途 | 是否推荐订阅 |
|---------|------|------------|
| **属性上报** | 设备物模型属性数据上报 | ✅ **必须** |
| **事件上报** | 设备物模型事件上报 | ✅ **必须** |
| **设备状态** | 设备上线/离线状态变化 | ✅ **必须** |
| **告警触发** | 告警规则触发事件 (AlarmRuleTrigger) | ✅ **必须** |
| **告警解除** | 告警规则解除事件 (AlarmRuleRelieve) | ✅ **必须** |
| **自定义消息更新** | `/user/update` 自定义主题 | 根据需求 |
| **自定义消息错误** | `/user/update/error` 错误上报 | 根据需求 |
| **OTA 版本信息** | 设备模块版本上报 | 根据需求 |
| **OTA 升级进度** | OTA 升级进度反馈 | 根据需求 |
| **OTA 固件查询** | 设备查询最新固件 | 根据需求 |
| **服务调用响应** | 平台服务调用返回结果 | 根据需求 |
| **属性设置响应** | 平台属性设置返回结果 | 根据需求 |
| **元数据上报** | 物模型元数据定义 | ❌ 不推荐 |

### 步骤 3：获取 AMQP 连接信息

创建订阅后，点击【详情】获取：

```yaml
连接信息:
  Host: amqp.iot.example.com
  Port: 5672
  Vhost: /
  Queue: cable_monitoring_queue_xxxx    # 唯一队列名

认证信息:
  Username: xxxxxxxxxxxxxxxx            # 自动生成
  Password: xxxxxxxxxxxxxxxx            # 自动生成
```

---

## 3. 连接参数说明

### 3.1 连接 URL 格式

```
amqp://{username}:{password}@{host}:{port}/{vhost}
```

**示例**：
```
amqp://user123:pass456@amqp.iot.example.com:5672/
```

### 3.2 Go 语言连接示例

```go
import amqp "github.com/rabbitmq/amqp091-go"

url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
    username,  // 从平台获取
    password,  // 从平台获取
    host,      // 如: amqp.iot.example.com
    port,      // 5672
    vhost,     // 通常为 "/"
)

conn, err := amqp.Dial(url)
if err != nil {
    log.Fatalf("Failed to connect: %v", err)
}
defer conn.Close()

channel, err := conn.Channel()
if err != nil {
    log.Fatalf("Failed to open channel: %v", err)
}
defer channel.Close()
```

### 3.3 QoS 设置（重要）

```go
// 设置预取数量，避免消息堆积
err = channel.Qos(
    1,     // prefetchCount: 每次只取 1 条消息
    0,     // prefetchSize: 不限制大小
    false, // global: 仅应用于当前 channel
)
```

**为什么要设置 QoS?**
- 防止消费者一次性拉取大量消息导致内存溢出
- 保证消息处理的稳定性和可控性

---

## 4. 消息结构详解

### 4.1 消息组成

每条 AMQP 消息由两部分组成：

```
┌─────────────────────────────────────┐
│          消息头 (Header)            │
│  - messageId: 消息唯一ID            │
│  - topic: MQTT 主题                 │
│  - generateTime: 生成时间戳(毫秒)   │
└─────────────────────────────────────┘
                  ↓
┌─────────────────────────────────────┐
│          消息体 (Body)              │
│  JSON 格式的具体数据                │
│  根据消息类型结构不同               │
└─────────────────────────────────────┘
```

### 4.2 消息头示例

```go
// AMQP Delivery 对象包含消息头信息
msg.MessageId    // "681c086ecf0c4c9f844dd124"
msg.Headers["topic"]         // "/NrateJMx/RJeDKWZauj/user/update"
msg.Headers["generateTime"]  // 1746667630187
```

### 4.3 消息体格式

消息体始终是 **JSON 字符串**，需要解析为对应的数据结构。

---

## 5. 消息类型与格式

### 5.1 属性上报 (Property Report)

#### 📌 消息特征
- **Topic 格式**:
  - **私有平台**: `$SYS/{productKey}/{deviceName}/property/post`
  - **阿里云**: `/{productKey}/{deviceName}/thing/property/post`
- **消息体包含**: `id`, `version`, `params`

> **注意**: 本项目使用私有 IoT 平台，Topic 格式为 `$SYS/{productKey}/{deviceName}/property/post`

#### 🔍 完整消息结构

```json
{
  "id": "1746668797",
  "version": "1.0",
  "params": {
    "charge_level": {
      "value": "2",
      "time": 1746668797
    },
    "battery_temperature": {
      "value": "26",
      "time": 1746668797
    },
    "ground_current_a": {
      "value": "12.5",
      "time": 1746668797
    },
    "temperature_1": {
      "value": "35.2",
      "time": 1746668797
    }
  }
}
```

#### ⚠️ 关键注意事项

1. **`params` 是一个 map[string]PropertyValueTime 结构**
2. **每个属性都包含 `value` 和 `time` 两个字段**
3. **`value` 可能是字符串或数字，需要做类型转换**
4. **`time` 是 Unix 时间戳（秒）**

#### ✅ Go 数据结构定义

```go
// PropertyReportMessage 属性上报消息
type PropertyReportMessage struct {
    ID      string                       `json:"id"`      // 消息ID
    Version string                       `json:"version"` // 协议版本
    Params  map[string]PropertyValueTime `json:"params"`  // 属性参数
}

// PropertyValueTime 属性值和时间戳
type PropertyValueTime struct {
    Value interface{} `json:"value"` // 可能是 string 或 number
    Time  int64       `json:"time"`  // Unix 时间戳(秒)
}
```

#### 🚨 常见错误示例

**❌ 错误的结构定义**：
```go
// 错误！params 不是简单的 map[string]float64
type PropertyReportMessage struct {
    ID     string             `json:"id"`
    Params map[string]float64 `json:"params"` // ❌ 缺少 time 字段
}
```

**✅ 正确的解析方式**：
```go
func (c *Consumer) handlePropertyReport(msg *PropertyReportMessage) error {
    for propName, propData := range msg.Params {
        // 提取值和时间戳
        value := propData.Value
        timestamp := propData.Time

        // 类型转换
        var floatValue float64
        switch v := value.(type) {
        case string:
            floatValue, _ = strconv.ParseFloat(v, 64)
        case float64:
            floatValue = v
        case int:
            floatValue = float64(v)
        }

        log.Printf("Property: %s = %.2f at %d", propName, floatValue, timestamp)
    }
    return nil
}
```

---

### 5.2 事件上报 (Event Report)

#### 📌 消息特征
- **Topic 格式**:
  - **私有平台**: `$SYS/{productKey}/{deviceName}/event/post`
  - **阿里云**: `/{productKey}/{deviceName}/thing/event/{eventIdentifier}/post`
- **消息体包含**: `id`, `version`, `params`

#### 🔍 完整消息结构

```json
{
  "id": "1746668435",
  "version": "1.0",
  "params": {
    "overheat_alarm": {
      "value": {
        "inverter_temperature": "11",
        "alarm_level": "warning"
      },
      "time": 1746668435
    }
  }
}
```

#### ⚠️ 关键注意事项

1. **事件的 `value` 字段可能是一个对象**（与属性上报不同）
2. **事件名称作为 `params` 的 key**
3. **仍然包含 `time` 时间戳**

#### ✅ Go 数据结构定义

```go
// EventReportMessage 事件上报消息
type EventReportMessage struct {
    ID      string                   `json:"id"`
    Version string                   `json:"version"`
    Params  map[string]EventValue    `json:"params"`
}

// EventValue 事件值（value 可能是对象）
type EventValue struct {
    Value interface{} `json:"value"` // 可能是 map[string]interface{}
    Time  int64       `json:"time"`
}
```

---

### 5.3 设备状态 (Device Status)

#### 📌 消息特征
- **Topic 格式**: 根据平台不同可能有差异
  - 通常包含设备标识和状态信息
- **消息体是扁平结构**（没有 `params`）

#### 🔍 设备上线消息

```json
{
  "clientIp": "172.16.116.61",
  "time": "2025-05-08 09:32:53",
  "productKey": "NrateJMx",
  "deviceName": "RJeDKWZauj",
  "status": "online"
}
```

#### 🔍 设备下线消息

```json
{
  "clientIp": "172.16.116.61",
  "time": "2025-05-08 09:32:31",
  "productKey": "NrateJMx",
  "deviceName": "RJeDKWZauj",
  "status": "offline"
}
```

#### ✅ Go 数据结构定义

```go
// DeviceStatusMessage 设备状态消息
type DeviceStatusMessage struct {
    ClientIP   string `json:"clientIp"`
    Time       string `json:"time"`       // 注意：时间格式是字符串
    ProductKey string `json:"productKey"`
    DeviceName string `json:"deviceName"`
    Status     string `json:"status"`     // "online" 或 "offline"
}
```

---

### 5.4 自定义消息更新 (User Update)

#### 📌 消息特征
- **Topic**: `/user/update`
- **消息体是透传的**，格式由用户自定义

#### 🔍 示例

```json
{
  "customField1": "value1",
  "customField2": 123,
  "data": {
    "nested": "object"
  }
}
```

#### ⚠️ 注意
- 消息内容**完全由设备端定义**
- 可能是文本或二进制格式
- 需要根据实际业务需求解析

---

### 5.5 自定义消息错误上报

#### 📌 消息特征
- **Topic**: `/user/update/error`

#### 🔍 示例

```json
{
  "content": "error",
  "generateTime": 1746332126,
  "messageId": "1746332126050",
  "topic": "/QrjKUuXE/5Csobg3zCO/user/update/error"
}
```

---

### 5.6 告警触发 (Alarm Trigger)

#### 📌 消息特征
- **Exchange 名称包含**: `AlarmRuleTrigger`
- **消息体是扁平结构**（没有 `params`）
- **时间戳单位**: 毫秒

#### 🔍 完整消息结构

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

#### ⚠️ 关键注意事项

1. **`id` 是告警记录 ID**（19 位长整数，需要使用 BigInt 避免 JavaScript 精度丢失）
2. **`deviceId` 是 IoT 平台设备 ID**（19 位长整数）
3. **`deviceName` 是设备名称**（新增字段，可直接使用，无需查询数据库）
4. **`productKey` 是产品Key**（新增字段）
5. **`generateValue` 是 JSON 字符串**，包含触发告警的属性值
6. **`level` 取值**: `Level1` (Info), `Level2` (Warning), `Level3` (Error), `Level4` (Critical)
7. **`category` 取值**: `Point` (属性点告警), `Device` (设备告警)
8. **`createTime` 是毫秒时间戳**

#### ✅ Go 数据结构定义

```go
// AlarmTriggerMessage IoT平台告警触发消息
type AlarmTriggerMessage struct {
    ID            int64  `json:"id"`            // 告警记录ID
    AlarmRuleID   int64  `json:"alarmRuleId"`   // 告警规则ID
    DeviceID      int64  `json:"deviceId"`      // 设备ID
    DeviceName    string `json:"deviceName"`    // 设备名称
    ProductKey    string `json:"productKey"`    // 产品Key
    CustomerID    int64  `json:"customerId"`    // 客户ID
    Category      string `json:"category"`      // 类别: Point, Device
    Level         string `json:"level"`         // 级别: Level1-Level4
    Status        string `json:"status"`        // 状态: Trigger
    GenerateValue string `json:"generateValue"` // 触发值 JSON
    CreateTime    int64  `json:"createTime"`    // 创建时间戳(毫秒)
}
```

---

### 5.7 告警解除 (Alarm Relieve)

#### 📌 消息特征
- **Exchange 名称包含**: `AlarmRuleRelieve`
- **消息体是扁平结构**（没有 `params`）
- **时间戳单位**: 毫秒

#### 🔍 完整消息结构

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
  "relieveReason": "",
  "modifiedId": 0,
  "modifiedName": "",
  "deleted": false
}
```

#### ⚠️ 关键注意事项

1. **`status` 取值**: `ManualRelieve` (手动解除), `AutoRelieve` (自动解除)
2. **`deviceName` 是设备名称**（新增字段，可直接使用）
3. **`productKey` 是产品Key**（新增字段）
4. **`restoreValue` 是恢复值 JSON 字符串**（新增字段，包含恢复时的属性值）
5. **`restoreTime` 是解除时间戳**（毫秒）
6. **`relieveReason` 是解除原因**（手动解除时由操作人填写，自动解除时为空）
7. **`modifiedName` 是操作人名称**（手动解除时有值，自动解除时为空）
8. **其他字段与告警触发消息相同**

#### ✅ Go 数据结构定义

```go
// AlarmRelieveMessage IoT平台告警解除消息
type AlarmRelieveMessage struct {
    ID            int64  `json:"id"`            // 告警记录ID
    AlarmRuleID   int64  `json:"alarmRuleId"`   // 告警规则ID
    DeviceID      int64  `json:"deviceId"`      // 设备ID
    DeviceName    string `json:"deviceName"`    // 设备名称
    ProductKey    string `json:"productKey"`    // 产品Key
    CustomerID    int64  `json:"customerId"`    // 客户ID
    Category      string `json:"category"`      // 类别: Point, Device
    Level         string `json:"level"`         // 级别: Level1-Level4
    Status        string `json:"status"`        // 状态: ManualRelieve, AutoRelieve
    GenerateValue string `json:"generateValue"` // 触发值 JSON
    RestoreValue  string `json:"restoreValue"`  // 恢复值 JSON
    CreateTime    int64  `json:"createTime"`    // 创建时间戳(毫秒)
    RestoreTime   int64  `json:"restoreTime"`   // 解除时间戳(毫秒)
    UpdateTime    int64  `json:"updateTime"`    // 更新时间戳(毫秒)
    RelieveReason string `json:"relieveReason"` // 解除原因
    ModifiedID    int64  `json:"modifiedId"`    // 操作人ID
    ModifiedName  string `json:"modifiedName"`  // 操作人名称
    Deleted       bool   `json:"deleted"`       // 是否已删除
}
```

---

### 5.8 OTA 版本信息上报

#### 📌 消息特征
- **Topic 后缀**: `/ota/version/post`

#### 🔍 示例

```json
{
  "deviceName": "5Csobg3zCO",
  "productKey": "QrjKUuXE",
  "moduleName": "default",
  "moduleVersion": "1.0.3",
  "messageCreateTime": 1746332126
}
```

#### ✅ Go 数据结构定义

```go
// OTAVersionMessage OTA版本信息消息
type OTAVersionMessage struct {
    DeviceName         string `json:"deviceName"`
    ProductKey         string `json:"productKey"`
    ModuleName         string `json:"moduleName"`
    ModuleVersion      string `json:"moduleVersion"`
    MessageCreateTime  int64  `json:"messageCreateTime"`
}
```

---

## 6. 开发注意事项

### 6.1 消息确认机制（ACK）

**✅ 必须手动确认消息**：

```go
msgs, err := channel.Consume(
    queueName,
    "",
    false,  // ⚠️ auto-ack = false（手动确认）
    false,
    false,
    false,
    nil,
)

for msg := range msgs {
    // 处理消息
    if err := handleMessage(msg); err != nil {
        // 处理失败，拒绝并重新入队
        msg.Nack(false, true)
    } else {
        // 处理成功，确认消息
        msg.Ack(false)
    }
}
```

**⚠️ 不确认消息的后果**：
- 30 秒后 ACK 超时
- 消息会被重新投递
- 大量未确认消息会阻塞队列

### 6.2 消息类型识别

**方法 1：根据 Exchange 名称判断**（推荐用于告警消息）

```go
exchange := msg.Exchange

// 告警触发消息
if strings.Contains(exchange, "AlarmRuleTrigger") {
    var triggerMsg AlarmTriggerMessage
    if err := json.Unmarshal(msg.Body, &triggerMsg); err == nil {
        // 处理告警触发
    }
}

// 告警解除消息
if strings.Contains(exchange, "AlarmRuleRelieve") {
    var relieveMsg AlarmRelieveMessage
    if err := json.Unmarshal(msg.Body, &relieveMsg); err == nil {
        // 处理告警解除
    }
}
```

**方法 2：根据 Topic 判断**（推荐用于属性/事件/状态消息）

```go
topic := msg.Headers["topic"].(string)

// 私有平台的 Topic 格式判断
if strings.Contains(topic, "/property/post") {
    // 属性上报
    // Topic: $SYS/{productKey}/{deviceName}/property/post
} else if strings.Contains(topic, "/event/post") {
    // 事件上报
    // Topic: $SYS/{productKey}/{deviceName}/event/post
}

// 从 Topic 中提取设备名称
parts := strings.Split(topic, "/")
if len(parts) >= 3 {
    deviceName := parts[2] // $SYS/{productKey}/{deviceName}/...
    // 示例: $SYS/onhmCWRn/Vt6JBlsmv3/property/post
    //       [0]  [1]       [2]         [3]      [4]
}
```

**方法 3：尝试解析 JSON 结构**

```go
var propMsg PropertyReportMessage
if err := json.Unmarshal(msg.Body, &propMsg); err == nil {
    if propMsg.ID != "" && propMsg.Params != nil {
        // 确认是属性上报
    }
}
```

### 6.3 连接断开重连

```go
func (c *Consumer) handleReconnect() {
    for {
        if c.conn == nil || c.conn.IsClosed() {
            log.Println("Connection lost, reconnecting...")
            if err := c.connect(); err != nil {
                log.Printf("Reconnect failed: %v", err)
                time.Sleep(5 * time.Second)
                continue
            }
            log.Println("Reconnected successfully")
        }
        time.Sleep(5 * time.Second)
    }
}
```

### 6.4 错误处理最佳实践

```go
func (c *Consumer) handleMessage(msg amqp.Delivery) {
    defer func() {
        if r := recover(); r != nil {
            log.Printf("Panic in handleMessage: %v", r)
            msg.Nack(false, true) // 拒绝并重新入队
        }
    }()

    // 处理消息逻辑...
}
```

---

## 7. 完整代码示例

### 7.1 完整的消费者实现

```go
package amqp

import (
    "encoding/json"
    "fmt"
    "log"
    "time"

    amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
    conn    *amqp.Connection
    channel *amqp.Channel
    config  Config
    done    chan bool
}

type Config struct {
    Host     string
    Port     int
    Username string
    Password string
    Vhost    string
    Queue    string
}

func NewConsumer(config Config) *Consumer {
    return &Consumer{
        config: config,
        done:   make(chan bool),
    }
}

func (c *Consumer) Start() error {
    if err := c.connect(); err != nil {
        return err
    }

    go c.consumeLoop()
    go c.handleReconnect()

    log.Println("✅ AMQP consumer started")
    return nil
}

func (c *Consumer) connect() error {
    url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
        c.config.Username,
        c.config.Password,
        c.config.Host,
        c.config.Port,
        c.config.Vhost,
    )

    conn, err := amqp.Dial(url)
    if err != nil {
        return fmt.Errorf("failed to dial: %w", err)
    }

    channel, err := conn.Channel()
    if err != nil {
        conn.Close()
        return fmt.Errorf("failed to open channel: %w", err)
    }

    // 设置 QoS
    err = channel.Qos(1, 0, false)
    if err != nil {
        channel.Close()
        conn.Close()
        return fmt.Errorf("failed to set QoS: %w", err)
    }

    c.conn = conn
    c.channel = channel

    log.Printf("🔗 Connected to AMQP: %s:%d", c.config.Host, c.config.Port)
    return nil
}

func (c *Consumer) consumeLoop() {
    for {
        select {
        case <-c.done:
            return
        default:
            if err := c.consume(); err != nil {
                log.Printf("❌ Consume error: %v", err)
                time.Sleep(5 * time.Second)
            }
        }
    }
}

func (c *Consumer) consume() error {
    msgs, err := c.channel.Consume(
        c.config.Queue,
        "",
        false, // manual ack
        false,
        false,
        false,
        nil,
    )
    if err != nil {
        return err
    }

    log.Printf("📡 Subscribed to queue: %s", c.config.Queue)

    for msg := range msgs {
        c.handleMessage(msg)
    }

    return nil
}

func (c *Consumer) handleMessage(msg amqp.Delivery) {
    defer func() {
        if r := recover(); r != nil {
            log.Printf("❌ Panic: %v", r)
            msg.Nack(false, true)
        }
    }()

    log.Printf("📨 Received: %s", string(msg.Body))

    // 获取 topic
    topic := ""
    if t, ok := msg.Headers["topic"].(string); ok {
        topic = t
    }

    // 根据 topic 路由
    if strings.Contains(topic, "/thing/property/post") {
        c.handlePropertyReport(msg)
    } else if strings.Contains(topic, "/device/status/") {
        c.handleDeviceStatus(msg)
    } else if strings.Contains(topic, "/thing/event/") {
        c.handleEventReport(msg)
    } else {
        log.Printf("⚠️  Unknown topic: %s", topic)
        msg.Ack(false) // 确认未知消息
    }
}

func (c *Consumer) handlePropertyReport(msg amqp.Delivery) {
    var propMsg PropertyReportMessage
    if err := json.Unmarshal(msg.Body, &propMsg); err != nil {
        log.Printf("❌ Parse error: %v", err)
        msg.Nack(false, false) // 拒绝但不重新入队
        return
    }

    log.Printf("📊 Property report ID=%s, %d properties",
        propMsg.ID, len(propMsg.Params))

    // 处理每个属性
    for name, data := range propMsg.Params {
        log.Printf("  - %s = %v (time: %d)", name, data.Value, data.Time)
    }

    msg.Ack(false) // 确认消息
}

func (c *Consumer) handleDeviceStatus(msg amqp.Delivery) {
    var statusMsg DeviceStatusMessage
    if err := json.Unmarshal(msg.Body, &statusMsg); err != nil {
        log.Printf("❌ Parse error: %v", err)
        msg.Nack(false, false)
        return
    }

    log.Printf("🔌 Device %s is now %s",
        statusMsg.DeviceName, statusMsg.Status)

    msg.Ack(false)
}

func (c *Consumer) handleReconnect() {
    for {
        select {
        case <-c.done:
            return
        default:
            if c.conn == nil || c.conn.IsClosed() {
                log.Println("⚠️  Connection lost, reconnecting...")
                if err := c.connect(); err != nil {
                    log.Printf("❌ Reconnect failed: %v", err)
                    time.Sleep(5 * time.Second)
                    continue
                }
                log.Println("✅ Reconnected")
            }
            time.Sleep(5 * time.Second)
        }
    }
}

func (c *Consumer) Stop() {
    close(c.done)
    if c.channel != nil {
        c.channel.Close()
    }
    if c.conn != nil {
        c.conn.Close()
    }
}
```

---

## 8. 常见问题 FAQ

### Q1: 属性上报的 `value` 字段是字符串还是数字？

**A**: 可能是两者之一，取决于设备端的实现。建议使用 `interface{}` 类型接收，然后做类型断言或转换：

```go
var floatValue float64
switch v := propData.Value.(type) {
case string:
    floatValue, _ = strconv.ParseFloat(v, 64)
case float64:
    floatValue = v
case int:
    floatValue = float64(v)
}
```

### Q2: 为什么我的消息一直被重复投递？

**A**: 可能原因：
1. 没有调用 `msg.Ack(false)` 确认消息
2. ACK 超时（处理时间超过 30 秒）
3. 连接断开导致未确认的消息重新入队

### Q3: 如何区分属性上报和事件上报？

**A**: 两种方法：
1. 检查 `topic` 是否包含 `/property/post` 或 `/event/`
2. 尝试解析 JSON 结构，属性上报的 `value` 通常是简单值，事件上报的 `value` 可能是对象

### Q4: 连接突然断开怎么办？

**A**: 实现自动重连机制（见第 6.3 节），定期检查连接状态并重新连接。

### Q5: 消息体中的时间戳是什么单位？

**A**:
- 属性/事件中的 `time` 字段：**Unix 时间戳（秒）**
- Header 中的 `generateTime`：**Unix 时间戳（毫秒）**
- 告警消息中的 `createTime`/`restoreTime`：**Unix 时间戳（毫秒）**

### Q6: 如何识别告警消息类型？

**A**: 告警消息通过 Exchange 名称识别：
- 告警触发：Exchange 包含 `AlarmRuleTrigger`
- 告警解除：Exchange 包含 `AlarmRuleRelieve`

### Q7: 告警消息中的 `deviceId` 如何关联到设备名称？

**A**: 告警消息中的 `deviceId` 是 IoT 平台的设备 ID（19 位长整数），需要通过本地数据库查询对应的 `deviceName`：

```go
// 根据 IoT 平台设备 ID 查找设备名称
device, err := store.GetDeviceByIoTID(msg.DeviceID)
if err == nil && device != nil {
    deviceName := device.DeviceName
}
```

### Q8: `generateValue` 字段的格式是什么？

**A**: `generateValue` 是一个 **JSON 字符串**，包含触发告警的属性值。需要先解析 JSON：

```go
var values map[string]interface{}
if err := json.Unmarshal([]byte(alarm.GenerateValue), &values); err == nil {
    // 示例: {"ground_current_a":"40"}
    if val, ok := values["ground_current_a"]; ok {
        log.Printf("Ground current A: %v", val)
    }
}
```

---

## 9. 参考资料

- [官方 Java AMQP 示例](https://github.com/iotali/java_amqp_example)
- [官方 PHP AMQP 示例](https://github.com/iotali/php_amqp_example)
- [官方 Node.js AMQP 示例](https://github.com/iotali/nodejs_amqp_example)
- [AMQP 0-9-1 协议规范](https://www.rabbitmq.com/amqp-0-9-1-reference.html)

---

## 10. 文档更新日志

| 版本 | 日期 | 更新内容 |
|-----|------|---------|
| v1.1 | 2026-03-02 | 新增告警触发和告警解除消息格式说明，更新消息类型识别方法，新增告警相关 FAQ |
| v1.0 | 2025-12-10 | 初始版本，包含所有消息类型详细说明 |

---

**如有疑问，请联系技术支持或查阅项目内部文档**。
