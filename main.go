package main

import (
	"fmt"
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: loading the file %s", err)
		return nil, err
	}

	if len(data) == 0{
		return nil, fmt.Errorf("file %s is empty", filename)
	}

	content := string(data)
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.TrimLeft(content, "\n")

	rawFile := strings.Split(content, "\n\n")

	blocksMap := make(map[rune][]string)
	charcode := rune(' ')

	for _, raw := range rawFile {
		lines := strings.Split(raw, "\n")
		if len(lines) < 8 {
			return nil, fmt.Errorf("invalid banner format: block has fewer than 8 lines")
		}
		blocksMap[charcode] = lines[:8]
		charcode++
	}

	return blocksMap, nil
}

func renderBanner(input string, blocksMap map[rune][]string) {
	segments := strings.Split(input, "\\n")

	for i, segment := range segments {
		if segment == "" {
			if i < len(segments)-1 {
				fmt.Println()
			}
			continue
		}
		for _, ch := range segment {
			if _, ok := blocksMap[ch]; !ok {
				fmt.Fprintf(os.Stderr, "Error: not a printable character %q", ch)
				os.Exit(1)
			}
		}
		for row := 0; row < 8; row++ {
			var result strings.Builder
			for _, ch := range segment {
				result.WriteString(blocksMap[ch][row])
			}
			fmt.Println(result.String())

		}
	}
}

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3{
		fmt.Fprintf(os.Stderr, "Usage: go run . text")
		os.Exit(1)
	}

	fontFile := "standard.txt"
	input:= os.Args[1]

	if len(os.Args) == 3{
		fontFile = os.Args[2] + ".txt"
	}

	data, _ := LoadBanner(fontFile)

	renderBanner(input, data)
	

}

