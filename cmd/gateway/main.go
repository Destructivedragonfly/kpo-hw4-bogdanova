// Точка входа API Gateway: только маршрутизация запросов
package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"vyshmarket/platform"
)

// proxyTo создаёт обратный прокси на указанный адрес
func proxyTo(rawURL string) http.Handler {
	target, err := url.Parse(rawURL)

	if err != nil {
		log.Fatalf("неверный адрес %q: %v", rawURL, err)
	}

	return httputil.NewSingleHostReverseProxy(target)
}

func main() {
	paymentsProxy := proxyTo(platform.Env("PAYMENTS_URL", "http://localhost:8081"))
	ordersProxy := proxyTo(platform.Env("ORDERS_URL", "http://localhost:8082"))

	// Всё про счета идёт в сервис платежей, всё про заказы идёт в сервис заказов
	mux := http.NewServeMux()
	mux.Handle("/accounts", paymentsProxy)
	mux.Handle("/accounts/", paymentsProxy)
	mux.Handle("/orders", ordersProxy)
	mux.Handle("/orders/", ordersProxy)

	addr := ":" + platform.Env("PORT", "8080")
	log.Printf("gateway слушает %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
