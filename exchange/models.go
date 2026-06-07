package exchange

type ConversionRates map[string]float64

func (c ConversionRates) ExistFrom(from string) bool {
	_, ok := c[from]

	return ok
}

type ExchangeRate struct {
	Result      string
	ErrorType   *string          `json:"error-type"`
	BaseCode    *string          `json:"base_code"`
	Conversions *ConversionRates `json:"conversion_rates"`
}

func (c ExchangeRate) IsError() bool {
	if c.Result == "error" {
		return true
	}
	return false
}

func (c ExchangeRate) ExistExchange(code string) bool {
	_, ok := (*c.Conversions)[code]
	return ok
}

/*
 * Get a exchange value
 */
func (c ConversionRates) CalcExchange(code string, value float64) float64 {
	exchange_mult, ok := c[code]
	if !ok {
		panic("Code Destiny not available")
	}

	conversion := value * exchange_mult
	return conversion
}

type AvailableCodes struct {
	Result         string
	SupportedCodes [][2]string `json:"supported_codes"`
}
