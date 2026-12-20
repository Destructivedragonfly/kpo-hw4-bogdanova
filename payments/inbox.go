package payments

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"vyshmarket/events"
)

// TaskHandler возвращает обработчик задач на оплату из очереди
// Он только сохраняет задачу в inbox
// Сама оплата выполняется отдельно
func TaskHandler(repo *Repository) func(body []byte) error {
	return func(body []byte) error {
		var task events.PaymentTask

		if err := json.Unmarshal(body, &task); err != nil || task.OrderID == "" {
			log.Printf("битое сообщение, пропускаем: %v", err)
			return nil // повтор не поможет - подтверждаем и забываем
		}

		return repo.SaveTask(context.Background(), task)
	}
}

// InboxProcessor выполняет сохранённые в inbox задачи
type InboxProcessor struct {
	Repo *Repository
}

// Run запускает цикл обработки, пока контекст не отменён
func (p *InboxProcessor) Run(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)

	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.drain(ctx)
		}
	}
}

// drain обрабатывает задачи, пока они есть
func (p *InboxProcessor) drain(ctx context.Context) {
	for {
		found, err := p.Repo.ProcessNext(ctx)

		if err != nil {
			log.Printf("обработка inbox: %v", err)
			return
		}

		if !found {
			return
		}
	}
}
