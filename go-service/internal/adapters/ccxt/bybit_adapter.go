package ccxt

import (
	"fmt"
	"go-service/internal/core/domain"

	ccxt "github.com/ccxt/ccxt/go/v4"
)

type BybitAdapter struct {
	client *ccxt.Bybit
}

// NewBybitAdapter
func NewBybitAdapter(apiKey, secret string) *BybitAdapter {
	//1. ccxt istemcisinin olusturulması

	exchange := ccxt.NewBybit(map[string]interface{}{
		"apiKey": apiKey,
		"secret": secret,
	})

	//test olacagı için sandbox modu acıyoruz.
	exchange.SetSandboxMode(true)
	return &BybitAdapter{
		client: exchange,
	}
}

func (b *BybitAdapter) ExecuteOrder(order *domain.Order) error {
	// yönü belirliyoruz
	side := "sell"
	if order.IsBuy {
		side = "buy"
	}

	fmt.Printf("[🚀 BYBIT ADAPTER] CCXT üzerinden API'ye İstek Atılıyor...\n")

	// ccxt go versioynunda create order kullanımı:
	// createorder(symbol, type, side, amount, options)

	result, err := b.client.CreateOrder(
		order.Coin,
		"limit",
		side,
		order.Quantity,
		ccxt.WithCreateOrderPrice(order.Price),
		ccxt.WithCreateOrderParams(order.Params),
	)
	if err != nil {
		return fmt.Errorf("ccxt borsa hatası: %w", err)
	}

	fmt.Printf("[✅ BAŞARILI] İşlem Bybit'te açıldı! Borsa Emir ID: %v\n\n", result.Id)

	return nil
}
