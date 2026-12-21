package main

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

// ANSI styles. Disabled automatically when NO_COLOR is set or stdout is not a terminal.
var (
	cReset  = "\033[0m"
	cBold   = "\033[1m"
	cDim    = "\033[2m"
	cBlue   = "\033[38;5;39m"
	cCyan   = "\033[38;5;45m"
	cGreen  = "\033[38;5;42m"
	cYellow = "\033[38;5;220m"
	cRed    = "\033[38;5;203m"
	cGray   = "\033[38;5;245m"
)

func initColors() {
	fi, err := os.Stdout.Stat()
	isTTY := err == nil && fi.Mode()&os.ModeCharDevice != 0
	if os.Getenv("NO_COLOR") != "" || !isTTY {
		cReset, cBold, cDim, cBlue, cCyan, cGreen, cYellow, cRed, cGray = "", "", "", "", "", "", "", "", ""
	}
}

func paint(style, s string) string { return style + s + cReset }

func ok(msg string, a ...any)   { fmt.Println(paint(cGreen, "✓ ") + fmt.Sprintf(msg, a...)) }
func warn(msg string, a ...any) { fmt.Println(paint(cYellow, "! ") + fmt.Sprintf(msg, a...)) }
func fail(msg string, a ...any) { fmt.Println(paint(cRed, "✗ ") + fmt.Sprintf(msg, a...)) }
func info(msg string, a ...any) { fmt.Println(paint(cGray, "• ") + fmt.Sprintf(msg, a...)) }

func clearScreen() { fmt.Print("\033[H\033[2J") }

func line(width int) string { return strings.Repeat("─", width) }

func section(title string) {
	fmt.Println()
	fmt.Println(paint(cBold+cCyan, title))
	fmt.Println(paint(cGray, line(utf8.RuneCountInString(title)+2)))
}

func header() { banner() }

// table prints rows with columns padded to the widest cell (rune aware).
func table(head []string, rows [][]string, colorCol map[int]func(string) string) {
	widths := make([]int, len(head))
	for i, h := range head {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, r := range rows {
		for i, c := range r {
			if n := utf8.RuneCountInString(c); n > widths[i] {
				widths[i] = n
			}
		}
	}
	pad := func(s string, w int) string { return s + strings.Repeat(" ", w-utf8.RuneCountInString(s)) }
	var hb strings.Builder
	for i, h := range head {
		hb.WriteString("  " + pad(h, widths[i]))
	}
	if strings.TrimSpace(hb.String()) != "" {
		fmt.Println(paint(cBold+cGray, hb.String()))
	}
	for _, r := range rows {
		var b strings.Builder
		for i, c := range r {
			cell := pad(c, widths[i])
			if f, okf := colorCol[i]; okf {
				cell = f(cell)
			}
			b.WriteString("  " + cell)
		}
		fmt.Println(b.String())
	}
}
