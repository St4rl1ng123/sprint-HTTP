package service

import (
	"errors"
	"log"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var (
	mixedTextError = errors.New("Смешанный текст")
)

//	func TestConvertToOpposite (testing.T){
//		cases := ["Привет", "---.-.-.--.-.-.-.-.-", "Притве.-."]
//	} TODO
func ConvertToOpposite(data []byte) (string, error) {
	isText, err := detectText(data)
	if err != nil {
		return "", mixedTextError
	}
	if isText {
		return morse.ToMorse(string(data)), nil
	}
	return morse.ToText(string(data)), nil
}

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
}
