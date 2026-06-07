package cmd

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/walesp3982/currency-converter/exchange"
)

type Query struct {
	From   string
	To     string
	Amount float64
}

func BuildQuery(params []string) Query {
	var from string
	var to string
	var amount float64

	if params[0] == "--from" {
		from = params[1]
	} else {
		panic(errors.New("Not found --from"))
	}
	if params[2] == "--to" {
		to = params[3]
	} else {
		panic(errors.New("Not found --from"))
	}

	if params[4] == "--amount" {
		str_amount := params[5]
		var err error
		amount, err = strconv.ParseFloat(str_amount, 64)
		if err != nil {
			panic("Amount convertion incorrect")
		}
	} else {
		panic(errors.New("Not found --amount"))
	}

	return NewQuery(from, to, amount)
}

func NewQuery(from string, to string, amount float64) Query {
	if len(to) > 3 || len(from) > 3 {
		panic("Invalid naming money")
	}
	if amount < 0 {
		panic("Invalid amount")
	}
	return Query{
		From:   strings.ToUpper(from),
		To:     strings.ToUpper(to),
		Amount: amount,
	}
}

func Convert(client *exchange.Client, cache *exchange.Cache, q Query) {
	var exchange *exchange.ConversionRates
	if cache.IsExistExchange(q.From) && cache.IsValidExchange(q.From) {
		fmt.Println(" -> Using cache")
		exchange = cache.GetExchange(q.From)
	} else {
		fmt.Println(" -> Fetching resources ")
		var err error
		exchange, err = client.GetRates(q.From)
		if err != nil {
			fmt.Println(err)
			return
		}
		if cache.IsExistExchange(q.From) {
			fmt.Println(" -> Updating cache")
			cache.UpdateRate(q.From, *exchange)
		} else {
			fmt.Println(" -> Creating cache")
			cache.AddNewRate(q.From, *exchange)
		}
	}

	// Realizamos la conversión
	if !exchange.ExistFrom(q.From) {
		panic("Convertion not available")
	}
	result := exchange.CalcExchange(q.To, q.Amount)

	fmt.Println("Conversión realizada, valor obtenido: ", result)

	h := NewHistory()
	h.ReadHistoryFile("history.json")
	h.AddExchange(q.From, q.To, q.Amount, result)
	h.WriteHistoryFile("history.json")
}
