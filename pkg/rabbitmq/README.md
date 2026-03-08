# RabbitMQ Package

This package provides a comprehensive RabbitMQ client for the Go10 application, offering easy-to-use interfaces for publishing messages, consuming messages, and managing RabbitMQ connections.

## Features

- **Connection Management**: Automatic connection handling with reconnection support
- **Message Publishing**: Publish messages to exchanges with routing keys
- **Message Consumption**: Consume messages from queues with custom handlers
- **Exchange & Queue Management**: Declare exchanges, queues, and bindings
- **Priority Queues**: Support for message prioritization with configurable max priority
- **Dead Letter Queues**: Comprehensive error handling with retry mechanisms and dead letter queues
- **Error Handling**: Comprehensive error handling with logging and retry logic
- **Configuration**: Easy configuration through TOML files
- **Health Checks**: Connection health monitoring

## Installation

The package uses the official RabbitMQ Go client:

```bash
go get github.com/rabbitmq/amqp091-go
```

## Configuration

Add RabbitMQ configuration to your TOML configuration file:

```toml
[rabbitmq]
host = "localhost"
port = 5672
username = "root"
password = "changeMe123"
vhost = "/"
prefetch_count = 10
connection_timeout = "30s"
heartbeat = "10s"
```

### Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `host` | string | localhost | RabbitMQ server hostname |
| `port` | int | 5672 | RabbitMQ server port |
| `username` | string | guest | RabbitMQ username |
| `password` | string | guest | RabbitMQ password |
| `vhost` | string | / | RabbitMQ virtual host |
| `prefetch_count` | int | 10 | Number of messages to prefetch |
| `connection_timeout` | duration | 30s | Connection timeout |
| `heartbeat` | duration | 10s | Heartbeat interval |

## Usage

### Basic Setup

```go
package main

import (
    "loan-service/pkg/config"
    "loan-service/pkg/logger"
    "loan-service/pkg/rabbitmq"
)

func main() {
    // Load configuration
    cfg, err := config.Load("./configs", "local")
    if err != nil {
        log.Fatal(err)
    }

    // Initialize logger
    appLogger := logger.NewLogger(cfg.Logger)

    // Create RabbitMQ connection
    rabbitmqClient, err := rabbitmq.NewConnection(cfg.RabbitMQ, appLogger)
    if err != nil {
        log.Fatal(err)
    }
    defer rabbitmqClient.Close()

    // Your application logic here
}
```

### Publishing Messages

```go
// Define a message
message := &rabbitmq.Message{
    ID:        "msg-123",
    Type:      "user.created",
    Data:      map[string]interface{}{"user_id": 123, "email": "user@example.com"},
    Timestamp: time.Now(),
    Headers:   map[string]interface{}{"source": "api"},
}

// Create a publisher
publisher := &rabbitmq.Publisher{
    ExchangeName: "user_events",
    RoutingKey:   "user.created",
    Mandatory:    false,
    Immediate:    false,
}

// Publish the message
err := rabbitmqClient.PublishMessage(publisher, message)
if err != nil {
    log.Printf("Failed to publish message: %v", err)
}
```

### Consuming Messages

```go
// Define a message handler
func handleUserCreated(msg *rabbitmq.Message) error {
    log.Printf("Received user created event: %s", msg.ID)
    
    // Process the message
    userID := msg.Data["user_id"].(float64)
    email := msg.Data["email"].(string)
    
    // Your business logic here
    log.Printf("Processing user %v with email %s", userID, email)
    
    return nil
}

// Create a consumer
consumer := &rabbitmq.Consumer{
    QueueName:    "user_events_queue",
    ExchangeName: "user_events",
    RoutingKey:   "user.created",
    Handler:      handleUserCreated,
    AutoAck:      false,
    Prefetch:     10,
}

// Start consuming messages
err := rabbitmqClient.ConsumeMessages(consumer)
if err != nil {
    log.Printf("Failed to start consumer: %v", err)
}
```

### Setting Up Exchanges and Queues

```go
// Declare an exchange
err := rabbitmqClient.DeclareExchange(
	"user_events",    // name
	"topic",          // type (direct, fanout, topic, headers)
	true,             // durable
	false,            // auto-delete
	false,            // internal
)
if err != nil {
	log.Printf("Failed to declare exchange: %v", err)
}

// Declare a queue
queue, err := rabbitmqClient.DeclareQueue(
	"user_events_queue", // name
	true,                // durable
	false,               // auto-delete
	false,               // exclusive
)
if err != nil {
	log.Printf("Failed to declare queue: %v", err)
}

// Bind queue to exchange
err = rabbitmqClient.BindQueue(
	"user_events_queue", // queue name
	"user_events",       // exchange name
	"user.created",      // routing key
)
if err != nil {
	log.Printf("Failed to bind queue: %v", err)
}
```

### Priority Queues

Priority queues allow you to process messages based on their priority level. Higher priority messages are processed first.

```go
// Declare a priority queue with max priority of 10
queue, err := rabbitmqClient.DeclarePriorityQueue("priority_queue", 10)
if err != nil {
	log.Printf("Failed to declare priority queue: %v", err)
}

// Publish a high priority message
message := &rabbitmq.Message{
	ID:        "urgent-msg-123",
	Type:      "urgent.notification",
	Data:      map[string]interface{}{"user_id": 123, "level": "critical"},
	Timestamp: time.Now(),
}

publisher := &rabbitmq.Publisher{
	ExchangeName: "notifications",
	RoutingKey:   "urgent",
}

// Publish with priority 8 (high priority)
err = rabbitmqClient.PublishPriorityMessage(publisher, message, 8)
if err != nil {
	log.Printf("Failed to publish priority message: %v", err)
}

// Publish a low priority message
lowPriorityMessage := &rabbitmq.Message{
	ID:        "normal-msg-456",
	Type:      "normal.notification",
	Data:      map[string]interface{}{"user_id": 456, "level": "info"},
	Timestamp: time.Now(),
}

// Publish with priority 2 (low priority)
err = rabbitmqClient.PublishPriorityMessage(publisher, lowPriorityMessage, 2)
if err != nil {
	log.Printf("Failed to publish priority message: %v", err)
}
```

**Priority Levels:**
- **0-3**: Low priority (processed last)
- **4-6**: Medium priority (processed after high priority)
- **7-10**: High priority (processed first)

### Dead Letter Queues (Error Handling)

Dead Letter Queues provide robust error handling by automatically routing failed messages to a separate queue for processing, with configurable retry mechanisms.

#### Basic Dead Letter Queue Setup

```go
// Declare the main exchange and queue
err := rabbitmqClient.DeclareExchange("user_events", "topic", true, false, false)
if err != nil {
	log.Fatal(err)
}

// Declare the main queue with dead letter configuration
mainQueue, err := rabbitmqClient.DeclareDeadLetterQueue(
	"user_events_queue",           // main queue name
	"user_events_dlx",            // dead letter exchange
	"user_events.failed",         // dead letter routing key
)
if err != nil {
	log.Fatal(err)
}

// Declare the dead letter exchange
err = rabbitmqClient.DeclareExchange("user_events_dlx", "direct", true, false, false)
if err != nil {
	log.Fatal(err)
}

// Declare the dead letter queue
deadLetterQueue, err := rabbitmqClient.DeclareQueue("user_events_failed_queue", true, false, false)
if err != nil {
	log.Fatal(err)
}

// Bind dead letter queue to dead letter exchange
err = rabbitmqClient.BindQueue("user_events_failed_queue", "user_events_dlx", "user_events.failed")
if err != nil {
	log.Fatal(err)
}

// Bind main queue to main exchange
err = rabbitmqClient.BindQueue("user_events_queue", "user_events", "user.created")
if err != nil {
	log.Fatal(err)
}
```

#### Dead Letter Queue with TTL

```go
// Declare a queue with TTL and dead letter configuration
// Messages will be moved to dead letter queue after 5 minutes if not processed
queue, err := rabbitmqClient.DeclareDeadLetterQueueWithTTL(
	"user_events_queue",           // main queue name
	"user_events_dlx",            // dead letter exchange
	"user_events.failed",         // dead letter routing key
	5*time.Minute,                // message TTL
)
if err != nil {
	log.Fatal(err)
}
```

#### Processing Dead Letter Messages

```go
// Handler for processing failed messages from dead letter queue
func handleFailedMessage(msg *rabbitmq.Message) error {
	log.Printf("Processing failed message: %s", msg.ID)
	
	// Extract retry count
	retryCount := 0
	if retryHeader, exists := msg.Headers["x-retry-count"]; exists {
		if count, ok := retryHeader.(float64); ok {
			retryCount = int(count)
		}
	}
	
	log.Printf("Message retry count: %d", retryCount)
	
	// Your error handling logic here
	// For example, send to monitoring system, log details, etc.
	
	return nil // Return nil to acknowledge the message
}

// Start consuming from dead letter queue
deadLetterConsumer := &rabbitmq.Consumer{
	QueueName:    "user_events_failed_queue",
	ExchangeName: "user_events_dlx",
	RoutingKey:   "user_events.failed",
	Handler:      handleFailedMessage,
	AutoAck:      false,
	Prefetch:     10,
}

// Start consuming with max retries of 3
err = rabbitmqClient.ConsumeDeadLetterMessages(deadLetterConsumer, 3)
if err != nil {
	log.Printf("Failed to start dead letter consumer: %v", err)
}
```

#### Enhanced Message Publishing with Retry Headers

```go
// When publishing messages, include headers for dead letter queue processing
message := &rabbitmq.Message{
	ID:        "msg-123",
	Type:      "user.created",
	Data:      map[string]interface{}{"user_id": 123, "email": "user@example.com"},
	Timestamp: time.Now(),
	Headers: map[string]interface{}{
		"x-original-exchange":    "user_events",        // Original exchange for retries
		"x-original-routing-key": "user.created",       // Original routing key for retries
		"x-retry-count":          0,                    // Initial retry count
		"x-source":               "api",                // Source identifier
	},
}

publisher := &rabbitmq.Publisher{
	ExchangeName: "user_events",
	RoutingKey:   "user.created",
}

err := rabbitmqClient.PublishMessage(publisher, message)
if err != nil {
	log.Printf("Failed to publish message: %v", err)
}
```

#### Dead Letter Queue Workflow

1. **Message Processing**: Message is consumed from main queue
2. **Processing Failure**: If processing fails, message is rejected with `requeue=false`
3. **Dead Letter Routing**: Message is automatically routed to dead letter queue
4. **Retry Processing**: Dead letter consumer processes the message
5. **Retry Logic**: If retry count < max retries, message is republished to original queue
6. **Final Failure**: If max retries exceeded, message is discarded or sent to monitoring

### Broadcasting Messages (Fanout Exchanges)

Fanout exchanges broadcast messages to all queues bound to them, regardless of routing keys. This is perfect for notifications, system events, or any scenario where you want multiple consumers to receive the same message.

#### Setting Up Broadcasting

```go
// Declare a fanout exchange for broadcasting
err := rabbitmqClient.DeclareFanoutExchange("system_notifications", true)
if err != nil {
	log.Fatal(err)
}

// Create multiple queues for different consumers
queue1, err := rabbitmqClient.DeclareQueue("email_notifications", true, false, false)
if err != nil {
	log.Fatal(err)
}

queue2, err := rabbitmqClient.DeclareQueue("sms_notifications", true, false, false)
if err != nil {
	log.Fatal(err)
}

queue3, err := rabbitmqClient.DeclareQueue("push_notifications", true, false, false)
if err != nil {
	log.Fatal(err)
}

// Bind all queues to the fanout exchange
// Note: For fanout exchanges, routing key is ignored
err = rabbitmqClient.BindQueue("email_notifications", "system_notifications", "")
if err != nil {
	log.Fatal(err)
}

err = rabbitmqClient.BindQueue("sms_notifications", "system_notifications", "")
if err != nil {
	log.Fatal(err)
}

err = rabbitmqClient.BindQueue("push_notifications", "system_notifications", "")
if err != nil {
	log.Fatal(err)
}
```

#### Broadcasting Messages

```go
// Create a broadcast message
broadcastMessage := &rabbitmq.Message{
	ID:        "broadcast-123",
	Type:      "system.maintenance",
	Data: map[string]interface{}{
		"message":    "System maintenance scheduled for 2:00 AM",
		"duration":   "2 hours",
		"severity":   "info",
		"timestamp":  time.Now(),
	},
	Timestamp: time.Now(),
	Headers: map[string]interface{}{
		"source":     "system_monitor",
		"priority":   "normal",
		"category":   "maintenance",
	},
}

// Broadcast the message to all bound queues
err := rabbitmqClient.BroadcastMessage("system_notifications", broadcastMessage)
if err != nil {
	log.Printf("Failed to broadcast message: %v", err)
}
```

#### Consuming Broadcast Messages

```go
// Email notification consumer
func handleEmailNotification(msg *rabbitmq.Message) error {
	log.Printf("Email service received: %s", msg.ID)
	
	// Extract data
	message := msg.Data["message"].(string)
	severity := msg.Data["severity"].(string)
	
	// Send email notification
	log.Printf("Sending email: %s (severity: %s)", message, severity)
	
	return nil
}

// SMS notification consumer
func handleSMSNotification(msg *rabbitmq.Message) error {
	log.Printf("SMS service received: %s", msg.ID)
	
	// Extract data
	message := msg.Data["message"].(string)
	
	// Send SMS notification
	log.Printf("Sending SMS: %s", message)
	
	return nil
}

// Push notification consumer
func handlePushNotification(msg *rabbitmq.Message) error {
	log.Printf("Push service received: %s", msg.ID)
	
	// Extract data
	message := msg.Data["message"].(string)
	
	// Send push notification
	log.Printf("Sending push notification: %s", message)
	
	return nil
}

// Start all consumers
emailConsumer := &rabbitmq.Consumer{
	QueueName:    "email_notifications",
	ExchangeName: "system_notifications",
	RoutingKey:   "", // Ignored for fanout exchanges
	Handler:      handleEmailNotification,
	AutoAck:      false,
	Prefetch:     10,
}

smsConsumer := &rabbitmq.Consumer{
	QueueName:    "sms_notifications",
	ExchangeName: "system_notifications",
	RoutingKey:   "", // Ignored for fanout exchanges
	Handler:      handleSMSNotification,
	AutoAck:      false,
	Prefetch:     10,
}

pushConsumer := &rabbitmq.Consumer{
	QueueName:    "push_notifications",
	ExchangeName: "system_notifications",
	RoutingKey:   "", // Ignored for fanout exchanges
	Handler:      handlePushNotification,
	AutoAck:      false,
	Prefetch:     10,
}

// Start consuming from all queues
err = rabbitmqClient.ConsumeMessages(emailConsumer)
if err != nil {
	log.Printf("Failed to start email consumer: %v", err)
}

err = rabbitmqClient.ConsumeMessages(smsConsumer)
if err != nil {
	log.Printf("Failed to start SMS consumer: %v", err)
}

err = rabbitmqClient.ConsumeMessages(pushConsumer)
if err != nil {
	log.Printf("Failed to start push consumer: %v", err)
}
```

#### Real-World Broadcasting Examples

**1. System Notifications**
```go
// Broadcast system status updates
func broadcastSystemStatus(status string, details map[string]interface{}) {
	message := &rabbitmq.Message{
		ID:        fmt.Sprintf("status-%d", time.Now().Unix()),
		Type:      "system.status_update",
		Data: map[string]interface{}{
			"status":    status,
			"details":   details,
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	err := rabbitmqClient.BroadcastMessage("system_events", message)
	if err != nil {
		log.Printf("Failed to broadcast system status: %v", err)
	}
}

// Usage
broadcastSystemStatus("healthy", map[string]interface{}{
	"cpu_usage":     "45%",
	"memory_usage":  "60%",
	"disk_usage":    "30%",
})
```

**2. User Activity Broadcasting**
```go
// Broadcast user login events
func broadcastUserLogin(userID int, userAgent string, ipAddress string) {
	message := &rabbitmq.Message{
		ID:        fmt.Sprintf("login-%d-%d", userID, time.Now().Unix()),
		Type:      "user.login",
		Data: map[string]interface{}{
			"user_id":     userID,
			"user_agent":  userAgent,
			"ip_address":  ipAddress,
			"timestamp":   time.Now(),
		},
		Timestamp: time.Now(),
	}

	err := rabbitmqClient.BroadcastMessage("user_events", message)
	if err != nil {
		log.Printf("Failed to broadcast user login: %v", err)
	}
}
```

**3. Order Status Updates**
```go
// Broadcast order status changes
func broadcastOrderStatus(orderID string, status string, customerID int) {
	message := &rabbitmq.Message{
		ID:        fmt.Sprintf("order-%s", orderID),
		Type:      "order.status_changed",
		Data: map[string]interface{}{
			"order_id":    orderID,
			"status":      status,
			"customer_id": customerID,
			"timestamp":   time.Now(),
		},
		Timestamp: time.Now(),
	}

	err := rabbitmqClient.BroadcastMessage("order_events", message)
	if err != nil {
		log.Printf("Failed to broadcast order status: %v", err)
	}
}
```

#### Broadcasting vs Direct Routing

| Feature | Fanout (Broadcast) | Direct/Topic |
|---------|-------------------|--------------|
| **Routing** | All bound queues receive message | Only queues with matching routing keys |
| **Use Case** | Notifications, system events | Work distribution, specific processing |
| **Routing Key** | Ignored | Required for message routing |
| **Queue Binding** | All queues get all messages | Selective message delivery |
| **Scalability** | Easy to add new consumers | Requires routing key configuration |

### Complete Example

```go
package main

import (
    "log"
    "time"

    "loan-service/pkg/config"
    "loan-service/pkg/logger"
    "loan-service/pkg/rabbitmq"
)

func main() {
    // Load configuration
    cfg, err := config.Load("./configs", "local")
    if err != nil {
        log.Fatal(err)
    }

    // Initialize logger
    appLogger := logger.NewLogger(cfg.Logger)

    // Create RabbitMQ connection
    rabbitmqClient, err := rabbitmq.NewConnection(cfg.RabbitMQ, appLogger)
    if err != nil {
        log.Fatal(err)
    }
    defer rabbitmqClient.Close()

    // Set up exchange and queue
    err = rabbitmqClient.DeclareExchange("user_events", "topic", true, false, false)
    if err != nil {
        log.Fatal(err)
    }

    queue, err := rabbitmqClient.DeclareQueue("user_events_queue", true, false, false)
    if err != nil {
        log.Fatal(err)
    }

    err = rabbitmqClient.BindQueue("user_events_queue", "user_events", "user.created")
    if err != nil {
        log.Fatal(err)
    }

    // Start consumer
    consumer := &rabbitmq.Consumer{
        QueueName:    "user_events_queue",
        ExchangeName: "user_events",
        RoutingKey:   "user.created",
        Handler:      handleUserCreated,
        AutoAck:      false,
        Prefetch:     10,
    }

    err = rabbitmqClient.ConsumeMessages(consumer)
    if err != nil {
        log.Fatal(err)
    }

    // Publish a message
    message := &rabbitmq.Message{
        ID:        "msg-123",
        Type:      "user.created",
        Data:      map[string]interface{}{"user_id": 123, "email": "user@example.com"},
        Timestamp: time.Now(),
    }

    publisher := &rabbitmq.Publisher{
        ExchangeName: "user_events",
        RoutingKey:   "user.created",
        Mandatory:    false,
        Immediate:    false,
    }

    err = rabbitmqClient.PublishMessage(publisher, message)
    if err != nil {
        log.Printf("Failed to publish message: %v", err)
    }

    // Keep the application running
    select {}
}

func handleUserCreated(msg *rabbitmq.Message) error {
    log.Printf("Received user created event: %s", msg.ID)
    log.Printf("User data: %+v", msg.Data)
    return nil
}
```

## Integration with Application

The RabbitMQ client is integrated into the main application structure:

```go
// In your application setup
app := application.NewApplication().
    WithConfig(cfg).
    WithLogger(appLogger).
    WithDatabase(db).
    WithRedis().
    WithRabbitMQ().  // Initialize RabbitMQ
    WithRepositories().
    WithAdapters().
    WithServices().
    WithHandlers()

// Access RabbitMQ client in your services
func (s *MyService) ProcessEvent() {
    message := &rabbitmq.Message{
        ID:   "event-123",
        Type: "event.processed",
        Data: map[string]interface{}{"status": "completed"},
    }
    
    publisher := &rabbitmq.Publisher{
        ExchangeName: "events",
        RoutingKey:   "event.processed",
    }
    
    s.app.RabbitMQ.PublishMessage(publisher, message)
}
```

## Error Handling

The package provides comprehensive error handling:

```go
// Check connection status
if !rabbitmqClient.IsConnected() {
    log.Println("RabbitMQ connection lost")
    // Attempt to reconnect
    err := rabbitmqClient.Reconnect()
    if err != nil {
        log.Printf("Failed to reconnect: %v", err)
    }
}

// Handle message processing errors
func handleMessage(msg *rabbitmq.Message) error {
    // If processing fails, the message will be requeued (if AutoAck is false)
    if err := processMessage(msg); err != nil {
        log.Printf("Failed to process message: %v", err)
        return err // Message will be requeued
    }
    return nil
}
```

## Best Practices

1. **Always check connection status** before publishing messages
2. **Use durable exchanges and queues** for production environments
3. **Implement proper error handling** in message handlers
4. **Set appropriate prefetch counts** based on your processing capacity
5. **Use meaningful routing keys** for better message organization
6. **Implement dead letter queues** for handling failed messages
7. **Monitor queue depths** and consumer counts
8. **Use message acknowledgments** for reliable message processing

### Priority Queue Best Practices

1. **Set reasonable max priority**: Use 10 as maximum priority for most use cases
2. **Use priority sparingly**: Don't make every message high priority
3. **Define priority levels**: Establish clear guidelines for priority values
4. **Monitor priority distribution**: Ensure high priority messages don't starve low priority ones
5. **Test priority ordering**: Verify that higher priority messages are processed first

### Dead Letter Queue Best Practices

1. **Set appropriate TTL**: Don't set TTL too low to avoid premature message expiration
2. **Limit retry attempts**: Set reasonable max retries (3-5) to prevent infinite loops
3. **Monitor dead letter queues**: Set up alerts for when messages accumulate in dead letter queues
4. **Log retry attempts**: Include retry count and original message details in logs
5. **Handle final failures**: Implement monitoring or alerting for messages that exceed max retries
6. **Use separate dead letter exchanges**: Keep dead letter routing separate from main business logic
7. **Include context in headers**: Store original routing information for proper retry handling

### Broadcasting Best Practices

1. **Use fanout exchanges**: Declare exchanges with type "fanout" for broadcasting
2. **Ignore routing keys**: For fanout exchanges, routing keys are ignored
3. **Bind all queues**: Bind all consumer queues to the fanout exchange
4. **Consider message volume**: Broadcasting sends to all queues, so monitor message volume
5. **Use durable exchanges**: Make fanout exchanges durable for production environments
6. **Monitor queue depths**: Ensure all bound queues can handle the broadcast message volume
7. **Consider consumer scaling**: Add more consumers to handle high-volume broadcasts

## Monitoring

Access the RabbitMQ Management UI at `http://localhost:15672` (username: `root`, password: `changeMe123`) to monitor:

- Queue depths and message rates
- Consumer connections and throughput
- Exchange and binding configurations
- Connection health and performance metrics

## Troubleshooting

### Common Issues

1. **Connection Refused**: Check if RabbitMQ service is running
2. **Authentication Failed**: Verify username/password in configuration
3. **Queue Not Found**: Ensure queue is declared before consuming
4. **Exchange Not Found**: Ensure exchange is declared before publishing

### Priority Queue Issues

1. **Priority Not Working**: Ensure queue is declared with `DeclarePriorityQueue` and max priority > 0
2. **Messages Not Ordered**: Check that consumer is not using multiple channels or prefetch > 1
3. **Priority Range Errors**: Ensure priority values are within the declared max priority range

### Dead Letter Queue Issues

1. **Messages Not Routing to DLQ**: Check that main queue has dead letter exchange configured
2. **Infinite Retry Loops**: Verify max retries configuration and ensure retry count is properly incremented
3. **Lost Message Context**: Ensure original exchange and routing key are stored in message headers
4. **TTL Not Working**: Check that TTL is set in milliseconds and queue is configured correctly

### Broadcasting Issues

1. **Messages Not Broadcasting**: Ensure exchange is declared as "fanout" type
2. **Some Consumers Not Receiving**: Check that all queues are bound to the fanout exchange
3. **Routing Key Confusion**: Remember that routing keys are ignored for fanout exchanges
4. **High Message Volume**: Monitor queue depths and scale consumers accordingly

### Debug Mode

Enable debug logging in your logger configuration to see detailed RabbitMQ operations:

```toml
[logger]
level = "debug"
format = "json"
output = "stdout"
```

## Dependencies

- `github.com/rabbitmq/amqp091-go` - Official RabbitMQ Go client
- `loan-service/pkg/config` - Configuration management
- `loan-service/pkg/logger` - Logging functionality

## License

This package is part of the Go10 application and follows the same license terms.
