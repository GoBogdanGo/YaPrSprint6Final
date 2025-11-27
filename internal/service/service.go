package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrUnknownFormat = errors.New("неверный формат ввода")

// конвертируем вход
func Convert(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ErrUnknownFormat
	}
	// находим текст
	if seemsText(s) {
		return morse.ToMorse(s), nil
	}
	// если текста не нашли, ищем морзянку
	if seemsMorse(s) {
		return morse.ToText(s), nil
	}
	// не нашли морзе - "проблема на вашей стороне"
	return "", ErrUnknownFormat
}

// ищем буквы и цифры
func seemsText(s string) bool {
	for _, a := range s {
		if (a >= '0' && a <= '9') ||
			(a >= 'A' && a <= 'Z') || (a >= 'a' && a <= 'z') ||
			(a >= 'А' && a <= 'Я') || (a >= 'а' && a <= 'я') {
			return true
		}
	}
	return false
}

func seemsMorse(s string) bool {
	for _, a := range s {
		switch a {
		case '.', '-', ' ':
			// ок
		default:
			return false
		}
	}
	return true
}
