package orders

import (
	"context"
	"encoding/json"
	"log"

	"vyshmarket/events"
)

// PaymentResultHandler возвращает обработчик событий об итоге оплаты
// Обновление статуса идемпотентно, поэтому inbox здесь не нужен
func PaymentResultHandler(repo *Repository) func(body []byte) error {
	return func(body []byte) error {
		var res events.PaymentResult

		if err := json.Unmarshal(body, &res); err != nil {
			log.Printf("битое сообщение, пропускаем: %v", err)
			return nil // повтор не поможет, подтверждаем и забываем
		}

		status := StatusCancelled
		if res.Success {
			status = StatusFinished
		}

		return repo.SetStatus(context.Background(), res.OrderID, status)
	}
}
