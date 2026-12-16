package currencycode

import (
	"errors"
	"strings"
)

type CurrencyCode struct {
	value string
}

func NewCurrencyCode(value string) (CurrencyCode, error) {
	if len(value) != 3 {
		return CurrencyCode{}, errors.New("Код валюти на 3 символи")
	}

	if value != strings.ToUpper(value) &&
		value != strings.ToLower(value) {
		return CurrencyCode{}, errors.New("Всі літери мають бути одного регістру")
	}

	for _, ch := range value {
		if !((ch >= 'A' && ch <= 'Z') ||
			(ch >= 'a' && ch <= 'z')) {
			return CurrencyCode{}, errors.New("Мають бути тільки літери")
		}
	}
	return CurrencyCode{
		value: strings.ToUpper(value),
	}, nil
}
func (c CurrencyCode) String() string {
	return c.value
}
