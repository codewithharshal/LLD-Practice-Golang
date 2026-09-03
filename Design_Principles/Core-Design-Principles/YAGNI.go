package main

import "fmt"

// "Just in case we need multiple payment providers, export formats,
// currencies, notification channels, etc. someday"

type PaymentProvider interface {
	Pay(amount float64) error
}

type StripeProvider struct{}

func (s StripeProvider) Pay(amount float64) error {
	fmt.Printf("Paid %.2f via Stripe\n", amount)
	return nil
}

type PayPalProvider struct{}

func (p PayPalProvider) Pay(amount float64) error {
	fmt.Printf("Paid %.2f via PayPal\n", amount)
	return nil
}

type CryptoProvider struct{}

func (c CryptoProvider) Pay(amount float64) error {
	fmt.Printf("Paid %.2f via Crypto\n", amount)
	return nil
}

type PaymentProviderFactory struct{}

func (f PaymentProviderFactory) Create(providerType string) PaymentProvider {
	switch providerType {
	case "paypal":
		return PayPalProvider{}
	case "crypto":
		return CryptoProvider{}
	default:
		return StripeProvider{}
	}
}

type NotificationConfig struct {
	Email bool
	SMS   bool
	Push  bool
	Slack bool
}

type Payment struct {
	Amount       float64
	Provider     PaymentProvider
	Notify       NotificationConfig
	CurrencyCode string
	ExchangeRate float64
}

func main() {
	factory := PaymentProviderFactory{}
	provider := factory.Create("stripe")

	p := Payment{
		Amount:       100,
		Provider:     provider,
		Notify:       NotificationConfig{Email: true},
		CurrencyCode: "USD",
		ExchangeRate: 1.0,
	}
	p.Provider.Pay(p.Amount)
}
