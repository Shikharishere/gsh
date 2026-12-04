package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
	"golang.org/x/term"
)

func main() {
	cfg := LoadConfig()
	reader := bufio.NewReader(os.Stdin)
	history := NewHistory(cfg.HistorySize)
	tabWidth := 4
	
	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd) // enable raw mode
	if err != nil {
		panic(err)
	}

	// return to the cooked mode
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	// vars to hold user inputs
	var line []rune
	cursor := 0
	buf := make([]byte, 3)

	// the prompt 👀
	printPrompt(cfg)
	
	for {

		// actually reading things from user
		n, err := reader.Read(buf)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue;
		}

		// checking for up and down keys
		if n == 3 && buf[0] == 27 && buf[1] == '[' {
			switch buf[2] {
			case 'A': // up
				if cmd, ok := history.Up(); ok {
					line = []rune(cmd)
					cursor = len(line)
					redrawLine(cfg, line, cursor)
				}
			case 'B': // down
				if cmd, ok := history.Down(); ok {
					line = []rune(cmd)
					cursor = len(line)
					redrawLine(cfg, line, cursor)
				}
			case 'C': // right
				if cursor < len(line) {
					cursor++;
					redrawLine(cfg, line, cursor)
				}
			case 'D': // left
				if cursor > 0 {
					cursor--;
					redrawLine(cfg, line, cursor)
				}
			}
			continue
		}

		if n == 1 {
			switch buf[0] {
			case 3: // Ctrl + C
				fmt.Print("\r\nSeeya 👋\r\n")
				return
			case 13, 10: // Enter(carriage return and line feed)
				fmt.Print("\r\n")
				input := string(line)

				// exec the command
				if err := execInput(input, history, cfg, int(os.Stdin.Fd()), oldState); err != nil {
					fmt.Fprintf(os.Stderr, "%v\r\n", err)
				}

				line = line[:0]
				cursor = 0
				printPrompt(cfg)

			case 127, 8: // backspace
				if len(line) > 0 {
					line = append(line[:cursor-1], line[cursor:]...)
					cursor--;
					redrawLine(cfg, line, cursor)
				}
			case 9: // tab
				spaces := make([]rune, tabWidth)
				for i := range spaces {
					spaces[i] = ' '
				}
				line = append(line[:cursor], append(spaces, line[cursor:]...)...)
				cursor += tabWidth
				redrawLine(cfg, line, cursor)
			case 12: // form feed / Ctrl + L (clear screen)
				fmt.Print("\x1b[2J\x1b[H")
				redrawLine(cfg, line, cursor)
			default:
				if buf[0] >= 32 && buf[0] <= 126 {
					ch := rune(buf[0])
					if cursor == len(line) {
						line = append(line, ch)
						cursor++;
						os.Stdout.Write([]byte{buf[0]})
					} else {
						line = append(line[:cursor], append([]rune{ch}, line[cursor:]...)...)
						cursor++;
						redrawLine(cfg, line, cursor)
					}
				}
			}
		}
	}
}

// redrawLine clears the current line, reprints the prompt + buffer,
// and moves the cursor back to its exact position.
func redrawLine(cfg Config, line []rune, cursor int) {
	fmt.Print("\r")
	printPrompt(cfg)
	fmt.Print(string(line))
	fmt.Print("\x1b[K") // clear any leftover characters to the right
	if diff := len(line) - cursor; diff > 0 {
		fmt.Printf("\x1b[%dD", diff)
	}
}

func execInput(input string, history *History, cfg Config, fd int, oldState *term.State) error {

	if strings.TrimSpace(input) == "" {
		return nil;
	}

	// add cmd to history
	history.Add(input)

	// split the input to separate the command and args
	args, err := ParseInput(input, cfg.Aliases)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return nil
	}

	switch args[0] {
	case "cd":
		target := ""
		if len(args) < 2 {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			target = home
		} else {
			target = args[1]
		}

		return os.Chdir(target)
	case "history":
		for i, cmd := range history.All() {
			fmt.Printf("%d %s\r\n", i+1, cmd)
		}
		return nil
	case "exit":
		term.Restore(fd, oldState)
		fmt.Println("Seeya 👋")
		os.Exit(0)
	}

	// restore cooked mode while running external commands
	term.Restore(fd, oldState)
	defer term.MakeRaw(fd)

	// prepare the command to exec
	cmd := exec.Command(args[0], args[1:]...)

	cmd.Stdin = os.Stdin

	// setting the output devices
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	// exec the command
	return cmd.Run()
}

func printPrompt(cfg Config) {
	// prompt releated shite
	dir, errDir := os.Getwd()
	hostname, errHost := os.Hostname()

	nc := cfg.Prompt.NameColor
	dc := cfg.Prompt.DirColor
	nameColor := color.RGB(nc[0], nc[1], nc[2]).PrintFunc()
	dirColor := color.RGB(dc[0], dc[1], dc[2]).PrintFunc()

	fmt.Print(cfg.Prompt.Emoji)

	if errHost == nil && errDir == nil {
		nameColor(" <" + hostname + "> ")
		if len(dir) > 20 {
			dirColor("'../" + filepath.Base(dir) + "' ")
		} else {
			dirColor("'" + dir + "' ")
		}
		return
	}

	nameColor(" gsh ")
}
