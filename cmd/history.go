package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Exchange struct {
	To        string
	From      string
	Amount    float64
	Result    float64
	Timestamp time.Time
}

type History struct {
	Exchanges []Exchange
}

func NewHistory() History {
	return History{
		Exchanges: []Exchange{},
	}
}

func (h *History) AddExchange(to string, from string, amount float64, result float64) {
	exchange := Exchange{
		To:        to,
		From:      from,
		Amount:    amount,
		Result:    result,
		Timestamp: time.Now(),
	}

	h.Exchanges = append(h.Exchanges, exchange)
}

func (h *History) ReadHistoryFile(path string) {
	file, err := os.Open(path)

	if err != nil {
		panic(err)
	}

	decoder := json.NewDecoder(file)
	decoder.Decode(&h)

}

func (h *History) WriteHistoryFile(path string) {
	file, err := os.Create(path)

	if err != nil {
		panic(err)
	}

	encoder := json.NewEncoder(file)
	encoder.Encode(&h)
}

func GetHistory(path string) {
	h := NewHistory()
	h.ReadHistoryFile(path)

	if len(h.Exchanges) == 0 {
		fmt.Println("No se tiene un historial")
		return
	}

	for _, exchange := range h.Exchanges {
		fmt.Printf("%s-%s %f -> %f", exchange.To, exchange.From, exchange.Amount, exchange.Result)
	}
}
