package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*m`)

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
		length := utf8.RuneCountInString(stripANSI(line))
		if length > maxWidth {
			maxWidth = length
		}
	}
	return maxWidth
}

func generateBoxLine(line string, width int) string {
	visibleLength := utf8.RuneCountInString(stripANSI(line))
	padding := width - visibleLength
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

func stripANSI(s string) string {
	return ansiEscape.ReplaceAllString(s, "")
}
