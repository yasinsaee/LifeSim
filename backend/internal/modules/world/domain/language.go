package domain

import "strings"

type Language struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func NewLanguage(code, name string) (Language, error) {
	l := Language{
		Code: strings.ToLower(strings.TrimSpace(code)),
		Name: strings.TrimSpace(name),
	}

	if l.Code == "" || l.Name == "" {
		return Language{}, ErrInvalidLanguage
	}

	return l, nil
}
