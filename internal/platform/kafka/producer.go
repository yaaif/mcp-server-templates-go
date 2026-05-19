package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type ProducerConfig struct {
	Brokers               []string
	ClientID              string
	ServiceHeartbeatTopic string
	SecurityProtocol      string
	SASLMechanism         string
	SASLUsername          string
	SASLPassword          string
	SSLCAFile             string
}

type ServiceHeartbeatMessage struct {
	ServiceName       string         `json:"serviceName"`
	ServiceInstanceID string         `json:"serviceInstanceId,omitempty"`
	Status            string         `json:"status"`
	OccurredAt        time.Time      `json:"occurredAt"`
	Metadata          map[string]any `json:"metadata,omitempty"`
}

type Producer struct {
	producer              *ckafka.Producer
	serviceHeartbeatTopic string
}

func NewProducer(cfg ProducerConfig) (*Producer, error) {
	if len(cfg.Brokers) == 0 {
		return nil, fmt.Errorf("kafka brokers are required")
	}

	clientID := strings.TrimSpace(cfg.ClientID)
	if clientID == "" {
		clientID = "template-mcp-service"
	}

	configMap := &ckafka.ConfigMap{
		"bootstrap.servers":        strings.Join(cfg.Brokers, ","),
		"client.id":                clientID,
		"acks":                     "all",
		"message.timeout.ms":       10000,
		"reconnect.backoff.ms":     50,
		"reconnect.backoff.max.ms": 1000,
		"socket.keepalive.enable":  true,
	}

	if strings.TrimSpace(cfg.SecurityProtocol) != "" {
		_ = configMap.SetKey("security.protocol", strings.TrimSpace(cfg.SecurityProtocol))
	}
	if strings.TrimSpace(cfg.SASLMechanism) != "" {
		_ = configMap.SetKey("sasl.mechanism", strings.TrimSpace(cfg.SASLMechanism))
	}
	if strings.TrimSpace(cfg.SASLUsername) != "" {
		_ = configMap.SetKey("sasl.username", strings.TrimSpace(cfg.SASLUsername))
	}
	if strings.TrimSpace(cfg.SASLPassword) != "" {
		_ = configMap.SetKey("sasl.password", strings.TrimSpace(cfg.SASLPassword))
	}
	if strings.TrimSpace(cfg.SSLCAFile) != "" {
		_ = configMap.SetKey("ssl.ca.location", strings.TrimSpace(cfg.SSLCAFile))
	}

	producer, err := ckafka.NewProducer(configMap)
	if err != nil {
		return nil, fmt.Errorf("create kafka producer: %w", err)
	}

	go func(events chan ckafka.Event) {
		for range events {
		}
	}(producer.Events())

	return &Producer{
		producer:              producer,
		serviceHeartbeatTopic: strings.TrimSpace(cfg.ServiceHeartbeatTopic),
	}, nil
}

func (p *Producer) PublishServiceHeartbeat(ctx context.Context, message ServiceHeartbeatMessage) error {
	if p == nil || p.producer == nil {
		return nil
	}
	if strings.TrimSpace(p.serviceHeartbeatTopic) == "" {
		return nil
	}

	message.ServiceName = strings.TrimSpace(message.ServiceName)
	if message.ServiceName == "" {
		return fmt.Errorf("service name is required")
	}
	if message.OccurredAt.IsZero() {
		message.OccurredAt = time.Now().UTC()
	}
	message.Status = strings.ToLower(strings.TrimSpace(message.Status))
	if message.Status == "" {
		message.Status = "up"
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("marshal service heartbeat payload: %w", err)
	}

	topic := p.serviceHeartbeatTopic
	if err := p.producer.Produce(&ckafka.Message{
		TopicPartition: ckafka.TopicPartition{
			Topic:     &topic,
			Partition: ckafka.PartitionAny,
		},
		Key:       []byte(message.ServiceName),
		Value:     payload,
		Timestamp: message.OccurredAt,
	}, nil); err != nil {
		return fmt.Errorf("publish service heartbeat message: %w", err)
	}

	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return nil
}

func (p *Producer) Close() error {
	if p == nil || p.producer == nil {
		return nil
	}
	p.producer.Flush(5000)
	p.producer.Close()
	return nil
}
