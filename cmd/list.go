package cmd

import (
	"fmt"

	"github.com/walesp3982/currency-converter/exchange"
)

func ListRegions(client *exchange.Client, cache *exchange.Cache) {
	// Fetching data of client
	exchanges := client.GetAvailablesRegions()

	for i := range exchanges {
		for _, v := range exchanges[i] {
			fmt.Print(" - ", v)
		}
		fmt.Println()
	}
}
