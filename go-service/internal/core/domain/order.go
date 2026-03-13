package domain

// Bizim sistemimizin anladığı, dış dünyadan bağımsız saf Emir nesnesi
type Order struct {
	Coin     string
	IsBuy    bool
	Quantity float64
	Price    float64

	Params map[string]interface{}
}
