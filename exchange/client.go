package exchange

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	fetch   http.Client
	baseUrl string
	apiKey  string
}

func NewClient(baseUrl string, apiKey string) Client {
	c := &http.Client{
		Timeout: 10 * time.Second,
	}

	return Client{
		fetch:   *c,
		baseUrl: baseUrl,
		apiKey:  apiKey,
	}
}

func (c Client) GetRates(baseCurrency string) (*ConversionRates, error) {
	var response ExchangeRate

	url := c.baseUrl + c.apiKey + "/latest/" + strings.ToUpper(baseCurrency)
	resp, err := c.fetch.Get(url)
	if err != nil {
		return nil, errors.New("Error to fetching data")
	}

	json.NewDecoder(resp.Body).Decode(&response)

	if response.IsError() {
		return nil, errors.New("failed code:" + *response.ErrorType)
	}
	return response.Conversions, nil
}

func (c Client) GetAvailablesRegions() [][2]string {
	var response AvailableCodes

	url := c.baseUrl + c.apiKey + "/codes"

	resp, err := c.fetch.Get(url)

	if err != nil {
		panic(err)
	}

	json.NewDecoder(resp.Body).Decode(&response)

	return response.SupportedCodes
}
