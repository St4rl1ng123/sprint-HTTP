package service

import (
	"errors"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertToOpposite(input string) (string, error) {
	//проверка на пустую строку
	if len(input) == 0 {
		return "", errors.New("пустая строка")
	}

	isMorse := isMorseCode(input)

	//конвертируем
	if isMorse {
		return morse.ToText(input), nil
	} else {
		return morse.ToMorse(input), nil
	}
}

func isMorseCode(s string) bool {
	for _, char := range s {
		switch char {
		case '.', '-', ' ':
			continue
		default:
			return false //если нет символа кода Морзе
		}
	}
	return true
}

//maybe workin?
/*
func ConvertToOpposite(data []byte) (string, error) {
	isText, err := detectText(data)
	if err != nil {
		return "", mixedTextError
	}
	if isText {
		return morse.ToMorse(string(data)), nil
	}
	return morse.ToText(string(data)), nil
} */

/*
func detectText(data []byte) (bool, error) {
	isMorse := false
	for symbol := range data {
		if int(symbol) == 45 || int(symbol) == 46 {
			isMorse = true
		} else if isMorse == true {
			log.Fatal("Смешанный текст")
			return true, mixedTextError
		}
	}
	return !isMorse, nil
} */
