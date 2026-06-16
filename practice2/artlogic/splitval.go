package artlogic

import (
	"errors"
	"strings"
)

func SplitInput(input string) []string {
	if strings.Contains(input, "\r\n") {
		inputs := strings.ReplaceAll(input, "\r\n", "\n")
		return strings.Split(inputs, "\n")
	} else {
		return strings.Split(input, "\\n")
	}
}

func ValidateInput(input string) (bool, error) {
	for _, char := range input {
		if char == '\n' || char == '\r' {
			continue
		}

		if char < 32 || char > 126 {
			return true, errors.New("invalid ascii character")
		}
	}
	return false, nil
}
