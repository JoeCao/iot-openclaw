package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"gopkg.in/yaml.v3"
)

// Config 配置结构
type Config struct {
	AMQP struct {
		Host     string `json:"host" yaml:"host"`
		Port     int    `json:"port" yaml:"port"`
		Username string `json:"username" yaml:"username"`
		Password string `json:"password" yaml:"password"`
		Vhost    string `json:"vhost" yaml:"vhost"`
		Queue    string `json:"queue" yaml:"queue"`
	} `json:"amqp" yaml:"amqp"`
	OpenClaw struct {
		URL     string `json:"url" yaml:"url"`
		Token   string `json:"token" yaml:"token"`
		AgentID string `json:"agent_id" yaml:"agent_id"`
		Timeout int    `json:"timeout" yaml:"timeout"`
	} `json:"openclaw" yaml:"openclaw"`
}

// IoTAlert IoT 平台告警结构
type IoTAlert struct {
	ID            int64  `json:"id"`
	AlarmRuleID   int64  `json:"alarmRuleId"`
	DeviceID      int64  `json:"deviceId"`
	DeviceName    string `json:"deviceName"`    // 设备名称
	ProductKey    string `json:"productKey"`    // 产品Key
	CustomerID    int64  `json:"customerId"`
	Category      string `json:"category"`
	Level         string `json:"level"`
	Status        string `json:"status"`
	GenerateValue string `json:"generateValue"`
	RestoreValue  string `json:"restoreValue,omitempty"`  // 恢复值（告警解除时）
	CreateTime    int64  `json:"createTime"`
	RestoreTime   int64  `json:"restoreTime,omitempty"`
	UpdateTime    int64  `json:"updateTime,omitempty"`
	RelieveReason string `json:"relieveReason,omitempty"`
	ModifiedID    int64  `json:"modifiedId,omitempty"`
	ModifiedName  string `json:"modifiedName,omitempty"`
	Deleted       bool   `json:"deleted,omitempty"`
}

// Consumer AMQP 消费者
type Consumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	config  *Config
	done    chan bool
}

func main() {
	// 加载配置
	config, err := loadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 创建消费者
	consumer := NewConsumer(config)

	// 启动消费者
	if err := consumer.Start(); err != nil {
		log.Fatalf("Failed to start consumer: %v", err)
	}

	// 等待退出信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
	consumer.Stop()
}

// loadConfig 加载配置文件
func loadConfig() (*Config, error) {
	config := &Config{}

	// 1. 尝试从 config.yaml 读取配置
	configFile := "config.yaml"
	if data, err := os.ReadFile(configFile); err == nil {
		if err := yaml.Unmarshal(data, config); err != nil {
			log.Printf("⚠️  Failed to parse %s: %v", configFile, err)
		} else {
			log.Printf("✅ Loaded config from %s", configFile)
		}
	}

	// 2. 环境变量覆盖配置文件（优先级更高）
	if host := os.Getenv("AMQP_HOST"); host != "" {
		config.AMQP.Host = host
	}
	if config.AMQP.Host == "" {
		config.AMQP.Host = "amqp.iot.example.com"
	}

	if config.AMQP.Port == 0 {
		config.AMQP.Port = 5672
	}

	if username := os.Getenv("AMQP_USERNAME"); username != "" {
		config.AMQP.Username = username
	}

	if password := os.Getenv("AMQP_PASSWORD"); password != "" {
		config.AMQP.Password = password
	}

	if vhost := os.Getenv("AMQP_VHOST"); vhost != "" {
		config.AMQP.Vhost = vhost
	}
	if config.AMQP.Vhost == "" {
		config.AMQP.Vhost = "/"
	}

	if queue := os.Getenv("AMQP_QUEUE"); queue != "" {
		config.AMQP.Queue = queue
	}

	// OpenClaw 配置
	if url := os.Getenv("OPENCLAW_URL"); url != "" {
		config.OpenClaw.URL = url
	}
	if config.OpenClaw.URL == "" {
		config.OpenClaw.URL = "http://127.0.0.1:18789/hooks/agent"
	}

	if token := os.Getenv("OPENCLAW_TOKEN"); token != "" {
		config.OpenClaw.Token = token
	}
	if config.OpenClaw.Token == "" {
		config.OpenClaw.Token = "79ab0f7588371fbbb0ffa7ff5addd9d8"
	}

	if agentID := os.Getenv("OPENCLAW_AGENT_ID"); agentID != "" {
		config.OpenClaw.AgentID = agentID
	}
	if config.OpenClaw.AgentID == "" {
		config.OpenClaw.AgentID = "iot-analyst"
	}

	if config.OpenClaw.Timeout == 0 {
		config.OpenClaw.Timeout = 30
	}

	// 验证必填配置
	if config.AMQP.Username == "" || config.AMQP.Password == "" || config.AMQP.Queue == "" {
		return nil, fmt.Errorf("missing required AMQP config: username, password, or queue")
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// NewConsumer 创建新的消费者
func NewConsumer(config *Config) *Consumer {
	return &Consumer{
		config: config,
		done:   make(chan bool),
	}
}

// Start 启动消费者
func (c *Consumer) Start() error {
	if err := c.connect(); err != nil {
		return err
	}

	go c.consumeLoop()
	go c.handleReconnect()

	log.Println("✅ AMQP consumer started, listening for alerts...")
	return nil
}

// connect 连接到 AMQP 服务器
func (c *Consumer) connect() error {
	url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		c.config.AMQP.Username,
		c.config.AMQP.Password,
		c.config.AMQP.Host,
		c.config.AMQP.Port,
		c.config.AMQP.Vhost,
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

	log.Printf("🔗 Connected to AMQP: %s:%d", c.config.AMQP.Host, c.config.AMQP.Port)
	return nil
}

// consumeLoop 消费循环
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

// consume 开始消费消息
func (c *Consumer) consume() error {
	msgs, err := c.channel.Consume(
		c.config.AMQP.Queue,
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

	log.Printf("📡 Subscribed to queue: %s", c.config.AMQP.Queue)

	for msg := range msgs {
		c.handleMessage(msg)
	}

	return nil
}

// handleMessage 处理消息
func (c *Consumer) handleMessage(msg amqp.Delivery) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("❌ Panic: %v", r)
			msg.Nack(false, true)
		}
	}()

	// 获取 Exchange 名称
	exchange := msg.Exchange

	// 只处理告警消息
	if strings.Contains(exchange, "AlarmRuleTrigger") {
		c.handleAlarmTrigger(msg)
	} else if strings.Contains(exchange, "AlarmRuleRelieve") {
		c.handleAlarmRelieve(msg)
	} else {
		// 非告警消息，直接确认
		msg.Ack(false)
	}
}

// handleAlarmTrigger 处理告警触发
func (c *Consumer) handleAlarmTrigger(msg amqp.Delivery) {
	var alert IoTAlert
	if err := json.Unmarshal(msg.Body, &alert); err != nil {
		log.Printf("❌ Parse alarm trigger error: %v", err)
		msg.Nack(false, false)
		return
	}

	log.Printf("🚨 Alarm Trigger: ID=%d, Device=%s (%s), Level=%s, Status=%s",
		alert.ID, alert.DeviceName, alert.ProductKey, alert.Level, alert.Status)

	// 转发到 OpenClaw
	if err := c.forwardToOpenClaw(alert); err != nil {
		log.Printf("❌ Forward to OpenClaw failed: %v", err)
		msg.Nack(false, true) // 重新入队
		return
	}

	log.Printf("✅ Alert forwarded to OpenClaw successfully")
	msg.Ack(false)
}

// handleAlarmRelieve 处理告警解除
func (c *Consumer) handleAlarmRelieve(msg amqp.Delivery) {
	var alert IoTAlert
	if err := json.Unmarshal(msg.Body, &alert); err != nil {
		log.Printf("❌ Parse alarm relieve error: %v", err)
		msg.Nack(false, false)
		return
	}

	log.Printf("✅ Alarm Relieve: ID=%d, Device=%s (%s), Status=%s, Reason=%s",
		alert.ID, alert.DeviceName, alert.ProductKey, alert.Status, alert.RelieveReason)

	// 转发到 OpenClaw
	if err := c.forwardToOpenClaw(alert); err != nil {
		log.Printf("❌ Forward to OpenClaw failed: %v", err)
		msg.Nack(false, true)
		return
	}

	log.Printf("✅ Alert relieve forwarded to OpenClaw successfully")
	msg.Ack(false)
}

// forwardToOpenClaw 转发告警到 OpenClaw
func (c *Consumer) forwardToOpenClaw(alert IoTAlert) error {
	// 序列化告警 JSON
	alertJSON, err := json.Marshal(alert)
	if err != nil {
		return fmt.Errorf("marshal alert error: %w", err)
	}

	// 构造 OpenClaw webhook payload
	payload := map[string]interface{}{
		"message": string(alertJSON),
		"agentId": c.config.OpenClaw.AgentID,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload error: %w", err)
	}

	// 发送到 OpenClaw
	req, err := http.NewRequest("POST", c.config.OpenClaw.URL, bytes.NewReader(payloadBytes))
	if err != nil {
		return fmt.Errorf("create request error: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.config.OpenClaw.Token)

	client := &http.Client{Timeout: time.Duration(c.config.OpenClaw.Timeout) * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("http request error: %w", err)
	}
	defer resp.Body.Close()

	// 检查响应状态码（200 OK 和 202 Accepted 都是成功）
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("openclaw returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// handleReconnect 处理重连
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

// Stop 停止消费者
func (c *Consumer) Stop() {
	close(c.done)
	if c.channel != nil {
		c.channel.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
	log.Println("✅ Consumer stopped")
}
