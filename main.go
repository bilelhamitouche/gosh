package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	var done bool
	var command string
	reader := bufio.NewReader(os.Stdin)
	for !done {
		fmt.Printf("> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			done = true
		}
		splittedInput := strings.Fields(strings.TrimSpace(input))
		actualInput := splittedInput[1:]
		command = splittedInput[0]
		switch command {
		case "echo":
			for i, v := range actualInput {
				if i == len(actualInput)-1 {
					fmt.Printf("%v\n", v)
				} else {
					fmt.Printf("%v ", v)
				}
			}
		case "pwd":
			dir, err := os.Getwd()
			if err != nil {
				fmt.Println("Cannot print current working directory")
			}
			fmt.Println(dir)
		case "exit":
			done = true
		case "":
			continue
		default:
			fmt.Println("Command not found")
		}
	}
}
