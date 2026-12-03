package main

import (
	"fmt"
	"strings"
	"time"
)

// ANSI escape codes: special text the terminal treats as commands.
const (
	clearScreen = "\033[H\033[2J" // clear the screen and move to the top
	gold        = "\033[38;5;220m"
	white       = "\033[97m"
	red         = "\033[38;5;203m"
	bold        = "\033[1m"
	reset       = "\033[0m" // back to normal text
)

// showTitle draws an animated title box for the game.
func showTitle() {
	name := "SCOPEPOKEMON"
	innerWidth := 31

	// 1. Reveal the name one letter at a time.
	for shown := 0; shown <= len(name); shown++ {
		drawTitle(name, shown, gold, innerWidth)
		time.Sleep(70 * time.Millisecond)
	}

	// 2. Flash the letters a few times.
	flashColors := []string{white, red, gold, white, gold}
	for _, color := range flashColors {
		drawTitle(name, len(name), color, innerWidth)
		time.Sleep(120 * time.Millisecond)
	}
	fmt.Println()
}

// drawTitle clears the screen and draws the box with the first `shown`
// letters of name visible. Hidden letters are spaces, so the box keeps its size.
func drawTitle(name string, shown int, letterColor string, innerWidth int) {
	letters := make([]string, len(name))
	for i, letter := range name {
		if i < shown {
			letters[i] = string(letter)
		} else {
			letters[i] = " "
		}
	}
	text := strings.Join(letters, " ") // "S C O P E ..."

	// Work out the spaces needed on each side to center the text.
	left := (innerWidth - len(text)) / 2
	right := innerWidth - len(text) - left

	border := strings.Repeat("═", innerWidth)
	empty := strings.Repeat(" ", innerWidth)

	fmt.Print(clearScreen)
	fmt.Println()
	fmt.Println(gold + "  ╔" + border + "╗" + reset)
	fmt.Println(gold + "  ║" + empty + "║" + reset)
	fmt.Println(gold + "  ║" + reset +
		strings.Repeat(" ", left) +
		bold + letterColor + text + reset +
		strings.Repeat(" ", right) +
		gold + "║" + reset)
	fmt.Println(gold + "  ║" + empty + "║" + reset)
	fmt.Println(gold + "  ╚" + border + "╝" + reset)
}
