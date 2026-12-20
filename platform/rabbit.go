package platform

import (
	"context"
	"errors"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Broker - тонкая обёртка над RabbitMQ.
type Broker struct {
	conn *amqp.Connection
	pub  *amqp.Channel // канал только для публикации
}

// ConnectBroker подключается к RabbitMQ и объявляет очереди.
func ConnectBroker(url string, queues ...string) (*Broker, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	pub, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	// Режим подтверждений: брокер отвечает, что принял сообщение.
	if err := pub.Confirm(false); err != nil {
		return nil, err
	}
	for _, q := range queues {
		if _, err := pub.QueueDeclare(q, true, false, false, false, nil); err != nil {
			return nil, err
		}
	}
	return &Broker{conn: conn, pub: pub}, nil
}

// Publish отправляет сообщение и ждёт подтверждения брокера.
func (b *Broker) Publish(ctx context.Context, queue string, body []byte) error {
	conf, err := b.pub.PublishWithDeferredConfirmWithContext(ctx, "", queue, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
	if err != nil {
		return err
	}
	ok, err := conf.WaitContext(ctx)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("брокер не подтвердил сообщение")
	}
	return nil
}

// Consume читает очередь и вызывает handle для каждого сообщения.
// Ack отправляется только после успешной обработки (at-least-once).
func (b *Broker) Consume(queue string, handle func(body []byte) error) error {
	ch, err := b.conn.Channel()
	if err != nil {
		return err
	}
	if err := ch.Qos(10, 0, false); err != nil {
		return err
	}
	msgs, err := ch.Consume(queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	go func() {
		for m := range msgs {
			if err := handle(m.Body); err != nil {
				log.Printf("ошибка обработки сообщения из %s: %v", queue, err)
				time.Sleep(time.Second) // небольшая пауза перед повтором
				_ = m.Nack(false, true) // вернуть сообщение в очередь
				continue
			}
			_ = m.Ack(false)
		}
	}()
	return nil
}

// Close закрывает соединение с брокером.
func (b *Broker) Close() {
	_ = b.conn.Close()
}
