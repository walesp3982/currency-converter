package main

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/walesp3982/currency-converter/cmd"
	"github.com/walesp3982/currency-converter/config"
	"github.com/walesp3982/currency-converter/exchange"
)

func main() {
	err := godotenv.Load()

	if err != nil {
		panic(err)
	}
	const FileHistory = "history.json"
	arguments := os.Args[1:]

	app_config := config.New()
	timeCache := time.Duration(app_config.CacheTTL) * time.Minute
	client := exchange.NewClient(app_config.BaseURL, app_config.APIKey)
	cache := exchange.NewCache(timeCache)

	cache.GetByFile("cache.json")
	defer cache.SaveInFile("cache.json")

	if len(arguments) == 0 {
		fmt.Println("Need also command for the program. Use help for more information")
		return
	}

	switch option := arguments[0]; option {
	case "help":
		fmt.Print("Helpppp")
	case "list":
		cmd.ListRegions(&client, &cache)
	case "history":
		cmd.GetHistory(FileHistory)
	case "convert":
		fmt.Println("Convirtiendo")
		if len(arguments) < 7 {
			fmt.Println("Requiered parameter")
			return
		}
		param := arguments[1:7]
		fmt.Println(param)
		q := cmd.BuildQuery(param)

		cmd.Convert(&client, &cache, q)

	default:
		fmt.Println("Command invalid")
	}
}
