package main

import (
	"bufio"
	"container/list"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"encoding/json/v2"

	"golang.org/x/term"
	"github.com/fatih/color"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	history := list.New()
	tabWidth := 4

	fd := int(os.Stdin.Fd())
	// enable raw mode
	oldState, err := term.MakeRaw(fd)

	if err != nil {
		panic(err)
	}

	// return to the cooked mode
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	// vars to hold user inputs
	var line []byte
	buf := make([]byte, 3)

	// the prompt 👀
	printPrompt()

	head := history.Front()
	curr := head
	
	for {

		// actually reading things from user
		n, err := reader.Read(buf)

		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}

		// checking for up and down keys
		if n == 3 && buf[0] == 27 && buf[1] == '[' {
			switch buf[2] {
			case 'A':
				if curr != nil {
					if val, ok := curr.Value.(string); ok {
						for range len(line) {
							fmt.Print("\b \b")
						}
						line = []byte(val)
					}
					fmt.Print(string(line))
					if curr.Next() != nil {
						curr = curr.Next()
					}
				}
			case 'B':
				if curr.Prev() != nil {
					curr = curr.Prev()

					if val, ok := curr.Value.(string); ok {
						for range len(line) {
							fmt.Print("\b \b")
						}
						line = []byte(val)
					}
					fmt.Print(string(line))
				}
			}
			continue
		}

		if n == 1 {
			switch buf[0] {
			case 3: // Ctrl + C
				fmt.Print("\r\nSeeya 💛")
				return
			case 13, 10: // Enter(carriage return and line feed)
				os.Stdout.Write([]byte{'\r', '\n'})
				// exec the command
				if err := execInput(string(line), history, int(os.Stdin.Fd()), oldState); err != nil {
					fmt.Fprintln(os.Stderr, err)
				}
				curr = history.Front()

				line = line[:0]
				fmt.Print("\r")
				printPrompt()

			case 127, 8: // backspace
				if len(line) > 0 {
					line = line[:len(line)-1]
					fmt.Print("\b \b")
				}
			case 9: // tab
				for range tabWidth {
					line = append(line, ' ')
				}
				fmt.Print("\t")
			case 12: // form feed
				if err := execInput("clear", history, int(os.Stdin.Fd()), oldState); err != nil {
					fmt.Fprintln(os.Stderr, err)
				}
				printPrompt()
			default:
				if buf[0] >= 32 && buf[0] <= 126 {
					line = append(line, buf[0])
					os.Stdout.Write([]byte{buf[0]})
				}
			}
		}
	}
}

func execInput(input string, history *list.List, fd int, oldState *term.State) error {

	history.PushFront(input)

	// split the input to separate the command and args
	args := strings.Split(input, " ")

	if len(args) == 0 {
		return nil
	}

	switch args[0] {
	case "cd":
		if len(args) < 2 {
			return errors.New("path required")
		}

		return os.Chdir(args[1])
	case "history":
		fmt.Print("history\r\n")
		return nil
	case "exit":
		term.Restore(fd, oldState)
		fmt.Println("Seeya 👋")
		os.Exit(0)
	}

	term.Restore(fd, oldState)

	// re-enable raw mode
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

func printPrompt() {
	// prompt releated shite
	dir, errDir := os.Getwd()
	hostname, err := os.Hostname()
	home, hasHome := os.LookupEnv("HOME")
	nameColor := color.New(color.FgCyan).PrintFunc()
	yellow := color.New(color.FgHiYellow).PrintFunc()
	emoji := "👀"
	
	if hasHome {
		file, err := os.ReadFile(home + "/gshrc.json")
		if err != nil {
			fmt.Println(os.Stderr, err)
		}

		// unmarshall json config file

		var config map[string]any
		err = json.Unmarshal(file, &config)
		if err != nil {
			fmt.Println(os.Stderr, err)
		}

		// check if prompt file is in config
		if prompt, hasPrompt := config["prompt"].(map[string]any); hasPrompt {
			if emj, exists := prompt["emoji"].(string); exists {
				emoji = emj
			} else if nmColor, exists := prompt["nameColor"].(string); exists {
				rgb := strings.Split(nmColor, " ")
				if len(rgb) == 3 {
					nameColor = color.RGB(rgb[0], rgb[1], rgb[2]).PrintFunc()
				}
			}
		}


	} else {
		fmt.Println(os.Stdout, "Warning: 'HOME' envar not set. Thus, not able to read config file, if any.")
	}

	fmt.Print(emoji)

	if err == nil && errDir == nil {
		if len(dir) > 20 {
			splittedDir := strings.Split(dir, "/")
			nameColor(" <" + hostname + "> ")
			yellow("' ../" + splittedDir[len(splittedDir) - 1] + "' ")
			return;
		} else {
			nameColor(" <" + hostname + "> ")
			yellow("'" + dir + "' ")
			return;
		}
	} else {
		fmt.Fprintln(os.Stderr, err)
	}

	cyan(" gsh")
}
