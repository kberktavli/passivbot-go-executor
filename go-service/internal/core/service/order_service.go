package service

import (
	"fmt"
	"go-service/internal/core/domain"
	"go-service/internal/core/ports"
)

type orderService struct {
	exchange ports.ExchangePort
}

func NewOrderService(exchange ports.ExchangePort) ports.OrderService {
	return &orderService{
		exchange: exchange,
	}
}

func (s *orderService) ProcessSignal(signal *domain.Signal) error {
	if signal.Amount <= 0 {
		return fmt.Errorf("hata: miktar 0'dan büyük olmalıdır.")
	}
	if signal.Price <= 0 {
		return fmt.Errorf("hata: fiyat 0'dan büyük olmalıdır.")
	}

	// dönüşüm, dto->entity
	// dış dünyadan gelen JSON agırlıklı "signal" nesnesini, kendi iç dünyamızdaki saf "order" nesnesine çeviriyoruz.
	isBuy := false
	if signal.Side == "buy" {
		isBuy = true
	}

	order := domain.Order{
		Coin:     signal.Symbol,
		IsBuy:    isBuy,
		Quantity: signal.Amount,
		Price:    signal.Price,
		Params:   signal.Params,
	}

	// terminalde işlemlerin nereden geçtigini görmek için küçük bir log
	fmt.Printf("\n[🛠️ SERVICE KATMANI] Sinyal işlendi ve saf Order nesnesine dönüştürüldü!\n")
	fmt.Printf("=> Hedef: %s | Alış mı?: %t | Miktar: %f | Fiyat: %f\n", order.Coin, order.IsBuy, order.Quantity, order.Price)

	// çıkış kapısına iletim (driven port)
	// biz işlemi yapmıyoruz, "exchangeport" sözleşmesini kim imzaladıysa ona paslıyoruz.
	err := s.exchange.ExecuteOrder(&order)
	if err != nil {
		return fmt.Errorf("borsa sözleşmesinde (executeorder) hata oluştu: %w", err)
	}
	return nil
}
