package service

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertToTextOrMorse(data string) (string, error) {

	flagMorse := true

	for _, r := range data {
		if r != '.' && r != '-' && r != ' ' {
			flagMorse = false
			break
		}
	}

	if flagMorse {
		return morse.ToText(data), nil
	} else {
		return morse.ToMorse(data), nil
	}

}
