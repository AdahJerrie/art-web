package artlogic

import "strings"

func BuildArt(input string, banner map[rune][]string) string {
	if input == "" {
		return input
	}

	splitted := SplitInput(input)
	var result strings.Builder

	for i, lines := range splitted {
		if lines == "" {
			if i < len(splitted) {
				continue
			}
			result.WriteString("\n")
		}
		renderbanner := RenderLine(input, banner)
		for _, line := range renderbanner {
			result.WriteString(line)
			result.WriteString("\n")
		}
	}
	return result.String()
}
