// Пакет platform содержит общий код для всех сервисов.
package platform

import "os"

// Env возвращает переменную окружения или значение по умолчанию.
func Env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
