package artlogic

import (
	"errors"
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	file, err := os.ReadFile(filename)
	if err != nil {
		return nil, errors.New("error reading file")
	}

	if len(file) == 0 {
		return nil, errors.New("empty file")
	}

	split := strings.Split(string(file), "\n")

	mapbanner := make(map[rune][]string)

	for i := 32; i < 127; i++ {
		char := rune(i)
		start := (i - 32) * 9
		if start+9 > len(split) {
			break
		}
		completeLine := split[start+1 : start+9]
		mapbanner[char] = completeLine
	}
	return mapbanner, nil
}
