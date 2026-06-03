//Пакет service предназначен для определения какой текст пришел: морзе или обычный
//если это морзе, то пакет его переконвертирует в обычный текст, если же пришёл текст,
//то пакет его переведёт в морзе.
package service

import (
	"errors"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)


//в strings не нашел ничего, что могло бы мне определить точные вхождения в строку,
//разве что contains, но он только определеяет входят ли символы и не исключает вхождение других
//это не защищает от предложения с точками и тире, так что я им пользоваться не стал


func ConvertMorse(data []byte) ([]byte, error) {

	if len(data) <= 0 {
		return data, errors.New("file is empty")
	}

	morseSymbols := map[string]bool{
		".": true,
		"-": true,
		" ": true,
	}

	for _, v := range string(data) {
		if morseSymbols[string(v)] != true {

			convertedString := morse.ToMorse(string(data))
			return []byte(convertedString), nil
		}
	}

	convertedString := morse.ToText(string(data))
	return []byte(convertedString), nil
}