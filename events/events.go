// Пакет events описывает сообщения, которыми обмениваются сервисы.
package events

// Названия очередей RabbitMQ.
const (
	QueuePaymentTasks   = "payment_tasks"   // заказы -> платежи: задача на оплату
	QueuePaymentResults = "payment_results" // платежи -> заказы: итог оплаты
)

// PaymentTask - задача на оплату заказа.
type PaymentTask struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
}

// PaymentResult - итог оплаты заказа.
type PaymentResult struct {
	OrderID string `json:"order_id"`
	Success bool   `json:"success"`
	Reason  string `json:"reason,omitempty"`
}
