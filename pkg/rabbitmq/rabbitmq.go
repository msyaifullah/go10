// pkg/rabbitmq/rabbitmq.go
package rabbitmq

import (
	"encoding/json"
	"fmt"
	"time"

	"loan-service/pkg/config"
	"loan-service/pkg/logger"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQClient struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	logger  *logger.Logger
	config  config.RabbitMQConfig
}

type Message struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
	Headers   map[string]interface{} `json:"headers,omitempty"`
}

type MessageHandler func(msg *Message) error

type Consumer struct {
	QueueName    string
	ExchangeName string
	RoutingKey   string
	Handler      MessageHandler
	AutoAck      bool
	Prefetch     int
}

type Publisher struct {
	ExchangeName string
	RoutingKey   string
	Mandatory    bool
	Immediate    bool
}

func NewConnection(cfg config.RabbitMQConfig, logger *logger.Logger) (*RabbitMQClient, error) {
	dsn := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
		cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.VHost)

	logger.Info("Connecting to RabbitMQ", map[string]interface{}{
		"host":  cfg.Host,
		"port":  cfg.Port,
		"vhost": cfg.VHost,
	})

	conn, err := amqp.Dial(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	err = channel.Qos(cfg.PrefetchCount, 0, false)
	if err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to set QoS: %w", err)
	}

	logger.Info("Successfully connected to RabbitMQ", map[string]interface{}{
		"host":           cfg.Host,
		"prefetch_count": cfg.PrefetchCount,
	})

	return &RabbitMQClient{
		conn:    conn,
		channel: channel,
		logger:  logger,
		config:  cfg,
	}, nil
}

func (r *RabbitMQClient) DeclareExchange(name, kind string, durable, autoDelete, internal bool) error {
	err := r.channel.ExchangeDeclare(name, kind, durable, autoDelete, internal, false, nil)
	if err != nil {
		return fmt.Errorf("failed to declare exchange %s: %w", name, err)
	}
	return nil
}

func (r *RabbitMQClient) DeclareQueue(name string, durable, autoDelete, exclusive bool) (amqp.Queue, error) {
	queue, err := r.channel.QueueDeclare(name, durable, autoDelete, exclusive, false, nil)
	if err != nil {
		return amqp.Queue{}, fmt.Errorf("failed to declare queue %s: %w", name, err)
	}
	return queue, nil
}

// DeclareQueueWithArgs declares a queue with additional arguments
func (r *RabbitMQClient) DeclareQueueWithArgs(name string, durable, autoDelete, exclusive bool, args amqp.Table) (amqp.Queue, error) {
	queue, err := r.channel.QueueDeclare(name, durable, autoDelete, exclusive, false, args)
	if err != nil {
		return amqp.Queue{}, fmt.Errorf("failed to declare queue %s: %w", name, err)
	}
	return queue, nil
}

// DeclarePriorityQueue declares a priority queue with the specified max priority
func (r *RabbitMQClient) DeclarePriorityQueue(name string, maxPriority int) (amqp.Queue, error) {
	args := amqp.Table{
		"x-max-priority": maxPriority,
	}

	queue, err := r.channel.QueueDeclare(name, true, false, false, false, args)
	if err != nil {
		return amqp.Queue{}, fmt.Errorf("failed to declare priority queue %s: %w", name, err)
	}

	r.logger.Info("Priority queue declared", map[string]interface{}{
		"queue":       name,
		"maxPriority": maxPriority,
	})

	return queue, nil
}

// DeclareDeadLetterQueue declares a queue with dead letter exchange configuration
func (r *RabbitMQClient) DeclareDeadLetterQueue(name, deadLetterExchange, deadLetterRoutingKey string) (amqp.Queue, error) {
	args := amqp.Table{
		"x-dead-letter-exchange":    deadLetterExchange,
		"x-dead-letter-routing-key": deadLetterRoutingKey,
	}

	queue, err := r.channel.QueueDeclare(name, true, false, false, false, args)
	if err != nil {
		return amqp.Queue{}, fmt.Errorf("failed to declare dead letter queue %s: %w", name, err)
	}

	r.logger.Info("Dead letter queue declared", map[string]interface{}{
		"queue":                name,
		"deadLetterExchange":   deadLetterExchange,
		"deadLetterRoutingKey": deadLetterRoutingKey,
	})

	return queue, nil
}

// DeclareDeadLetterQueueWithTTL declares a queue with dead letter exchange and TTL configuration
func (r *RabbitMQClient) DeclareDeadLetterQueueWithTTL(name, deadLetterExchange, deadLetterRoutingKey string, messageTTL time.Duration) (amqp.Queue, error) {
	args := amqp.Table{
		"x-dead-letter-exchange":    deadLetterExchange,
		"x-dead-letter-routing-key": deadLetterRoutingKey,
		"x-message-ttl":             int(messageTTL.Milliseconds()),
	}

	queue, err := r.channel.QueueDeclare(name, true, false, false, false, args)
	if err != nil {
		return amqp.Queue{}, fmt.Errorf("failed to declare dead letter queue with TTL %s: %w", name, err)
	}

	r.logger.Info("Dead letter queue with TTL declared", map[string]interface{}{
		"queue":                name,
		"deadLetterExchange":   deadLetterExchange,
		"deadLetterRoutingKey": deadLetterRoutingKey,
		"messageTTL":           messageTTL.String(),
	})

	return queue, nil
}

func (r *RabbitMQClient) BindQueue(queueName, exchangeName, routingKey string) error {
	err := r.channel.QueueBind(queueName, routingKey, exchangeName, false, nil)
	if err != nil {
		return fmt.Errorf("failed to bind queue %s to exchange %s: %w", queueName, exchangeName, err)
	}
	return nil
}

func (r *RabbitMQClient) PublishMessage(pub *Publisher, msg *Message) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	headers := amqp.Table{}
	for k, v := range msg.Headers {
		headers[k] = v
	}

	publishing := amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now(),
		Headers:      headers,
		MessageId:    msg.ID,
		Type:         msg.Type,
	}

	err = r.channel.Publish(pub.ExchangeName, pub.RoutingKey, pub.Mandatory, pub.Immediate, publishing)
	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}

// PublishPriorityMessage publishes a message with priority to a priority queue
func (r *RabbitMQClient) PublishPriorityMessage(pub *Publisher, msg *Message, priority uint8) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	headers := amqp.Table{}
	for k, v := range msg.Headers {
		headers[k] = v
	}

	publishing := amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now(),
		Headers:      headers,
		MessageId:    msg.ID,
		Type:         msg.Type,
		Priority:     priority,
	}

	err = r.channel.Publish(pub.ExchangeName, pub.RoutingKey, pub.Mandatory, pub.Immediate, publishing)
	if err != nil {
		return fmt.Errorf("failed to publish priority message: %w", err)
	}

	r.logger.Info("Priority message published", map[string]interface{}{
		"messageId":  msg.ID,
		"priority":   priority,
		"exchange":   pub.ExchangeName,
		"routingKey": pub.RoutingKey,
	})

	return nil
}

// BroadcastMessage broadcasts a message to all queues bound to a fanout exchange
// Note: For fanout exchanges, routing key is ignored as messages are sent to all bound queues
func (r *RabbitMQClient) BroadcastMessage(exchangeName string, msg *Message) error {
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal broadcast message: %w", err)
	}

	headers := amqp.Table{}
	for k, v := range msg.Headers {
		headers[k] = v
	}

	publishing := amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now(),
		Headers:      headers,
		MessageId:    msg.ID,
		Type:         msg.Type,
	}

	// For fanout exchanges, routing key is ignored
	err = r.channel.Publish(exchangeName, "", false, false, publishing)
	if err != nil {
		return fmt.Errorf("failed to broadcast message: %w", err)
	}

	r.logger.Info("Message broadcasted", map[string]interface{}{
		"messageId": msg.ID,
		"type":      msg.Type,
		"exchange":  exchangeName,
	})

	return nil
}

// DeclareFanoutExchange declares a fanout exchange for broadcasting messages
func (r *RabbitMQClient) DeclareFanoutExchange(name string, durable bool) error {
	err := r.channel.ExchangeDeclare(name, "fanout", durable, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to declare fanout exchange %s: %w", name, err)
	}

	r.logger.Info("Fanout exchange declared", map[string]interface{}{
		"exchange": name,
		"type":     "fanout",
		"durable":  durable,
	})

	return nil
}

func (r *RabbitMQClient) ConsumeMessages(consumer *Consumer) error {
	msgs, err := r.channel.Consume(consumer.QueueName, "", consumer.AutoAck, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to start consuming from queue %s: %w", consumer.QueueName, err)
	}

	go func() {
		for msg := range msgs {
			var message Message
			if err := json.Unmarshal(msg.Body, &message); err != nil {
				if !consumer.AutoAck {
					msg.Nack(false, true)
				}
				continue
			}

			if err := consumer.Handler(&message); err != nil {
				if !consumer.AutoAck {
					msg.Nack(false, true)
				}
				continue
			}

			if !consumer.AutoAck {
				msg.Ack(false)
			}
		}
	}()

	return nil
}

// ConsumeDeadLetterMessages starts consuming messages from a dead letter queue for error handling
func (r *RabbitMQClient) ConsumeDeadLetterMessages(consumer *Consumer, maxRetries int) error {
	msgs, err := r.channel.Consume(consumer.QueueName, "", consumer.AutoAck, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to start consuming from dead letter queue %s: %w", consumer.QueueName, err)
	}

	go func() {
		for msg := range msgs {
			var message Message
			if err := json.Unmarshal(msg.Body, &message); err != nil {
				if !consumer.AutoAck {
					msg.Nack(false, false) // Don't requeue, message is corrupted
				}
				continue
			}

			// Check retry count from headers
			retryCount := 0
			if retryHeader, exists := message.Headers["x-retry-count"]; exists {
				if count, ok := retryHeader.(float64); ok {
					retryCount = int(count)
				}
			}

			// Process the message
			if err := consumer.Handler(&message); err != nil {
				if retryCount < maxRetries {
					// Increment retry count and republish to main queue
					message.Headers["x-retry-count"] = retryCount + 1

					// Extract original routing information from headers
					originalExchange := "default_exchange"
					originalRoutingKey := "default_routing_key"

					if exchange, exists := message.Headers["x-original-exchange"]; exists {
						if ex, ok := exchange.(string); ok {
							originalExchange = ex
						}
					}

					if routingKey, exists := message.Headers["x-original-routing-key"]; exists {
						if rk, ok := routingKey.(string); ok {
							originalRoutingKey = rk
						}
					}

					// Republish to original queue
					publisher := &Publisher{
						ExchangeName: originalExchange,
						RoutingKey:   originalRoutingKey,
						Mandatory:    false,
						Immediate:    false,
					}

					if republishErr := r.PublishMessage(publisher, &message); republishErr != nil {
						r.logger.Error("Failed to republish message after error", map[string]interface{}{
							"messageId":  message.ID,
							"retryCount": retryCount + 1,
							"error":      republishErr.Error(),
						})
					}

					r.logger.Info("Message republished for retry", map[string]interface{}{
						"messageId":  message.ID,
						"retryCount": retryCount + 1,
						"exchange":   originalExchange,
						"routingKey": originalRoutingKey,
					})
				} else {
					r.logger.Error("Message exceeded max retries, discarding", map[string]interface{}{
						"messageId":  message.ID,
						"retryCount": retryCount,
						"maxRetries": maxRetries,
					})
				}

				if !consumer.AutoAck {
					msg.Ack(false) // Acknowledge the message from dead letter queue
				}
				continue
			}

			// Message processed successfully
			if !consumer.AutoAck {
				msg.Ack(false)
			}

			r.logger.Info("Dead letter message processed successfully", map[string]interface{}{
				"messageId":  message.ID,
				"retryCount": retryCount,
			})
		}
	}()

	return nil
}

func (r *RabbitMQClient) IsConnected() bool {
	return r.conn != nil && !r.conn.IsClosed()
}

func (r *RabbitMQClient) Close() error {
	var errs []error

	if r.channel != nil {
		if err := r.channel.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close channel: %w", err))
		}
	}

	if r.conn != nil {
		if err := r.conn.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close connection: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing RabbitMQ client: %v", errs)
	}

	return nil
}
