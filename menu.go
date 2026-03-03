package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type MenuOption struct {
	Label       string
	Description string
	Run         func() error
}

func SelectMenuOption(options []MenuOption) (int, error) {
	restore, err := setRawTerminal()
	if err != nil {
		return selectByNumber(options)
	}
	defer restore()
	return selectWithArrows(options)
}

func selectWithArrows(options []MenuOption) (int, error) {
	reader := bufio.NewReader(os.Stdin)
	selected := 0

	for {
		renderMenu(options, selected, true)
		b, err := reader.ReadByte()
		if err != nil {
			return -1, err
		}

		switch {
		case b >= '1' && int(b-'1') < len(options):
			return int(b - '1'), nil
		case b == '\n' || b == '\r':
			return selected, nil
		case b == 0x1b:
			b2, err := reader.ReadByte()
			if err != nil || b2 != '[' {
				continue
			}
			b3, err := reader.ReadByte()
			if err != nil {
				continue
			}
			if b3 == 'A' {
				selected--
				if selected < 0 {
					selected = len(options) - 1
				}
			} else if b3 == 'B' {
				selected = (selected + 1) % len(options)
			}
		}
	}
}

func selectByNumber(options []MenuOption) (int, error) {
	reader := bufio.NewReader(os.Stdin)
	for {
		renderMenu(options, 0, false)
		fmt.Printf("Choose 1-%d and press Enter: ", len(options))
		line, err := reader.ReadString('\n')
		if err != nil {
			return -1, err
		}
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err == nil && n >= 1 && n <= len(options) {
			return n - 1, nil
		}
		fmt.Println("Invalid input.")
	}
}

func renderMenu(options []MenuOption, selected int, arrows bool) {
	fmt.Print("\033[H\033[2J")
	fmt.Println("Choose a mode:")
	if arrows {
		fmt.Printf("Use Up/Down + Enter, or press 1-%d.\n", len(options))
	} else {
		fmt.Printf("Use 1-%d.\n", len(options))
	}
	fmt.Println()
	for i, opt := range options {
		prefix := "  "
		if i == selected {
			prefix = "> "
		}
		fmt.Printf("%s%d) %s\n", prefix, i+1, opt.Label)
		fmt.Printf("   %s\n", opt.Description)
	}
	fmt.Println()
}

func setRawTerminal() (func(), error) {
	saveCmd := exec.Command("stty", "-g")
	saveCmd.Stdin = os.Stdin
	orig, err := saveCmd.Output()
	if err != nil {
		return nil, err
	}
	origState := strings.TrimSpace(string(orig))

	rawCmd := exec.Command("stty", "cbreak", "-echo")
	rawCmd.Stdin = os.Stdin
	if err := rawCmd.Run(); err != nil {
		return nil, err
	}

	return func() {
		restoreCmd := exec.Command("stty", origState)
		restoreCmd.Stdin = os.Stdin
		_ = restoreCmd.Run()
		fmt.Print("\n")
	}, nil
}
