package gorb

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type Gorb struct {}

var hadError bool = false

func main() {
	args := os.Args[1:]

	if len(args) > 1 {
		fmt.Println("Usage: gorb [script]")
		os.Exit(1)
	} else if len(args) == 1 {
		runFile(args[0])
	} else {
		runREPL()
	}
}

func runFile(fileName string) {
	contents, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	run(string(contents))
	if hadError {
		os.Exit(65)
	}

}

func runREPL() {
	var prompt string

	for {
		fmt.Print("> ")
		fmt.Scan(&prompt)

		if prompt == "" {
			break
		}

		run(prompt)
		hadError = false
	}
}

func run(source string) {
	tokens := strings.Split(source, " ")

	for token := range tokens {
		fmt.Println(token)
	}
}

func Error(line int, message string) {
	report(line, "", message)
}

func report(line int, where string, message string) {
	fmt.Fprintf(os.Stderr, "[ line %d ] Error%s: %s\n", line, message, message)
	hadError = true
}
