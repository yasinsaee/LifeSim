package domain

import "strings"

type Currency struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
}

func NewCurrency(code, name, symbol string) (Currency, error) {
	c := Currency{
		Code:   strings.ToUpper(strings.TrimSpace(code)),
		Name:   strings.TrimSpace(name),
		Symbol: strings.TrimSpace(symbol),
	}

	if len(c.Code) != 3 || c.Name == "" {
		return Currency{}, ErrInvalidCurrency
	}

	return c, nil
}
