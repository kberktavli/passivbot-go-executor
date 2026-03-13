package ports

import "go-service/internal/core/domain"

// 1. driving ports (giriş sözleşmesi)
// gofiber handler bu arayüzü kullanarak service'e ulasacak.
type OrderService interface {
	ProcessSignal(signal *domain.Signal) error
}

// 2. driven ports (çıkıs sözlesmesi)
// servis bu arayüzü kullanarak ccxt/borsaya ulasacak
type ExchangePort interface {
	ExecuteOrder(order *domain.Order) error
}
