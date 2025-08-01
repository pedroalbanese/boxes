package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

func main() {
	input := readInput()
	box := createBox(input)
	fmt.Println(box)
}

func readInput() []string {
	var lines []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func createBox(lines []string) string {
	width := getMaxLineWidth(lines)
	box := generateHorizontalLine(width + 8) + "\n"

	for _, line := range lines {
		box += generateBoxLine(line, width)
	}

	box += generateHorizontalLine(width + 8)
	return box
}

func getMaxLineWidth(lines []string) int {
	maxWidth := 0
	for _, line := range lines {
		length := utf8.RuneCountInString(line)
		if length > maxWidth {
			maxWidth = length
		}
	}
	return maxWidth
}

func generateBoxLine(line string, width int) string {
	padding := width - utf8.RuneCountInString(line)
	return fmt.Sprintf("/* %s%s */\n", line, getPadding(padding))
}

func getPadding(length int) string {
	if length < 0 {
		length = 0
	}
	return strings.Repeat(" ", length)
}

func generateHorizontalLine(width int) string {
	return "/" + strings.Repeat("*", width-4) + "/"
}
