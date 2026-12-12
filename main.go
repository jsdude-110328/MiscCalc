package main

import (
	"bufio"
	"fmt"
	"misc_calc/src"
	"os"
	"strings"
	"time"
)

func main() {
	fmt.Println("Welcome to MiscCalc.")
	reader := bufio.NewReader(os.Stdin)

MainLoop:
	for {
		fmt.Print("> ")

		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Enter a valid command.")
			return
		}

		var words []string = strings.Fields(strings.TrimSpace(line))
		command := strings.ToLower(words[0])
		switch command {

		case "fibbo":
			src.Fibbo_Fact(words, command)
		case "fact":
			src.Fibbo_Fact(words, command)

		case "q":
			fmt.Println("Ending the program...")
			time.Sleep(1 * time.Second)
			break MainLoop
		default:
			fmt.Println("Enter a valid command.")

		}
	}
}
