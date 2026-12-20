// Точка входа сервиса заказов
package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"vyshmarket/events"
	"vyshmarket/orders"
	"vyshmarket/platform"
)

func main() {
	// Контекст отменяется по сигналу остановки
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Подключаемся к базе и брокеру
	db, err := platform.ConnectDB(ctx, platform.Env("DATABASE_URL", ""), orders.Schema+platform.OutboxSchema)

	if err != nil {
		log.Fatalf("база данных: %v", err)
	}

	defer db.Close()

	broker, err := platform.ConnectBroker(platform.Env("RABBITMQ_URL", ""),
		events.QueuePaymentTasks, events.QueuePaymentResults)

	if err != nil {
		log.Fatalf("брокер: %v", err)
	}

	defer broker.Close()

	repo := orders.NewRepository(db)

	// Фоновая отправка задач на оплату из outbox в очередь
	relay := &platform.OutboxRelay{DB: db, Broker: broker, Queue: events.QueuePaymentTasks}
	go relay.Run(ctx)

	// Читаем результаты оплаты и обновление статусов заказов
	if err := broker.Consume(events.QueuePaymentResults, orders.PaymentResultHandler(repo)); err != nil {
		log.Fatalf("подписка на очередь: %v", err)
	}

	// HTTP API
	mux := http.NewServeMux()
	orders.NewHandler(repo).Register(mux)
	server := &http.Server{Addr: ":" + platform.Env("PORT", "8082"), Handler: mux}

	go func() {
		<-ctx.Done()
		_ = server.Shutdown(context.Background())
	}()

	log.Printf("orders слушает %s", server.Addr)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
