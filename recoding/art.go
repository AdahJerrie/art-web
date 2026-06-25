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

	var result []string 

	for _, lines := range splittext {
		for row := 0; row < 8; row++ {
			var out strings.Builder
			for _, char := range lines {
				start := (int(char)-32)*9
				out.WriteString(splitbanner[start+row])
			}
			result = append(result, out.String())
		}
	}
	return strings.Join(result, "\n"), nil
}
