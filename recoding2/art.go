package main

import (
	"fmt"
	"os"
	"strings"
)

func BuildArt(text, banner string) (string, error) {
	file, err := os.ReadFile(banner)
	if err != nil {
		return "", fmt.Errorf("error reading file")
	}

	splittext := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	splitbanner := strings.Split(strings.ReplaceAll(string(file), "\r\n", "\n"), "\n")[1:]

	var result strings.Builder

	for _, lines := range splittext {
		for row := 0; row < 8; row++ {
			for _, char := range lines {
				start := (int(char) - 32) * 9
				result.WriteString(splitbanner[start+row])
			}
			result.WriteString("\n")
		}
	}
	return result.String(), nil
}
