package queue

import (
	"context"
	"strconv"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	deliveryQueue = "webhook_deliveries_v2"
	deliveryDLX   = "webhook_dlx"
	deliveryDLQ   = "webhook_deliveries_dlq"
)

type RabbitMQ struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewRabbitMQ(url string) (*RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	if err := ch.ExchangeDeclare(deliveryDLX, "direct", true, false, false, false, nil); err != nil {
		_ = conn.Close()
		return nil, err
	}

	if _, err := ch.QueueDeclare(deliveryDLQ, true, false, false, false, nil); err != nil {
		_ = conn.Close()
		return nil, err
	}

	if err := ch.QueueBind(deliveryDLQ, deliveryQueue, deliveryDLX, false, nil); err != nil {
		_ = conn.Close()
		return nil, err
	}

	args := amqp.Table{
		"x-dead-letter-exchange":    deliveryDLX,
		"x-dead-letter-routing-key": deliveryQueue,
	}
	if _, err := ch.QueueDeclare(deliveryQueue, true, false, false, false, args); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &RabbitMQ{conn: conn, ch: ch}, nil
}

func (r *RabbitMQ) PublishDelivery(ctx context.Context, deliveryID uint) error {
	return r.ch.PublishWithContext(ctx, "", deliveryQueue, false, false, amqp.Publishing{
		ContentType:  "text/plain",
		DeliveryMode: amqp.Persistent,
		Body:         []byte(strconv.FormatUint(uint64(deliveryID), 10)),
	})
}

func (r *RabbitMQ) ConsumeDeliveries(prefetch int) (<-chan amqp.Delivery, error) {
	ch, err := r.conn.Channel()
	if err != nil {
		return nil, err
	}
	if err := ch.Qos(prefetch, 0, false); err != nil {
		return nil, err
	}
	return ch.Consume(deliveryQueue, "", false, false, false, false, nil)
}

func (r *RabbitMQ) Close() error {
	return r.conn.Close()
}
