package constants

type Currency string

const (
	CurrencyIDR Currency = "IDR"
	CurrencyUSD Currency = "USD"
	CurrencyEUR Currency = "EUR"
	CurrencySGD Currency = "SGD"
	CurrencyMYR Currency = "MYR"
	CurrencyPHP Currency = "PHP"
)

var SupportedCurrencies = map[Currency]bool{
	CurrencyIDR: true,
	CurrencyUSD: true,
	CurrencyEUR: true,
	CurrencySGD: true,
	CurrencyMYR: true,
	CurrencyPHP: true,
}

func IsValidCurrency(code string) bool {
	return SupportedCurrencies[Currency(code)]
}
