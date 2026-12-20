// Точка входа сервиса платежей
package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"vyshmarket/events"
	"vyshmarket/payments"
	"vyshmarket/platform"
)

func main() {
	// Контекст отменяется по сигналу остановки
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Подключаемся к базе и брокеру
	db, err := platform.ConnectDB(ctx, platform.Env("DATABASE_URL", ""), payments.Schema+platform.OutboxSchema)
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

	repo := payments.NewRepository(db)

	// Inbox: сохраняем пришедшие задачи в базу
	if err := broker.Consume(events.QueuePaymentTasks, payments.TaskHandler(repo)); err != nil {
		log.Fatalf("подписка на очередь: %v", err)
	}

	// Inbox: выполняем задачи и пишем результат в outbox
	processor := &payments.InboxProcessor{Repo: repo}
	go processor.Run(ctx)

	// Outbox: отправляем результаты в очередь
	relay := &platform.OutboxRelay{DB: db, Broker: broker, Queue: events.QueuePaymentResults}
	go relay.Run(ctx)

	// HTTP API
	mux := http.NewServeMux()
	payments.NewHandler(repo).Register(mux)
	server := &http.Server{Addr: ":" + platform.Env("PORT", "8081"), Handler: mux}

	go func() {
		<-ctx.Done()
		_ = server.Shutdown(context.Background())
	}()

	log.Printf("payments слушает %s", server.Addr)
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
