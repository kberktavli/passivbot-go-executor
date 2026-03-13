package domain

// passivbot'tan gelen ham(dto) verinin modeli.
type Signal struct {
	Symbol string                 `json:"symbol"`
	Type   string                 `json:"type"`
	Side   string                 `json:"side"`
	Amount float64                `json:"amount"`
	Price  float64                `json:"price"`
	Params map[string]interface{} `json:"params"`
}
