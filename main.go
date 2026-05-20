package main

import (
	// "fmt"
	"bufio"
	"fmt"
	"os"
	"strings"
)

// defines a single REPL command with its metadata and execution logic.
type cliCommand struct {
    name string
    description string
    callback func() error
}

// returns all available CLI commands.
func commands() map[string]cliCommand {
    return map[string]cliCommand{
        "exit": {
            name: "exit",
            description: "Exit the Pokedex",
            callback: exitCommand,
        },

        "help": {
            name: "help",
            description: "Displays a help message",
            callback: helpCommand,
        },
    }
}

// end the program 
func exitCommand() error {
    fmt.Println("Closing the Pokedex... Goodbye!")
    os.Exit(0)

    return nil
}

// prints all available commands and their descriptions.
func helpCommand() error {
    println("Welcome to the Pokedex!")
    println("Usage:\n")

    for k, v := range commands() {
        fmt.Printf("%v: %v\n", k, v.description)
    }

    return nil
}


func main() {

    // Initializing a scanner to read input continuously from the stdin
    scanner := bufio.NewScanner(os.Stdin)


    // Start the Read-Eval-Print Loop
    for {
        fmt.Print("Pokedex > ")

        // Scan() reads the next line of input from stdin.
        scanner.Scan()

        // passing the stdin to the cleaninput function
        firtWord := cleanInput(scanner.Text())[0]
        // fmt.Printf("Your command was: %v\n", firtWord)

        command, exists := commands()[firtWord]
        if exists{
            err := command.callback()

            if err != nil {
                fmt.Printf("Error executing command: %v", err)
            }
        }
    }

}

// normalizing a raw input string into a slice of lowercase tokens on whitespaces and trimming extra whitespaces.
func cleanInput(text string) []string {
    words := strings.Fields(text) // Fields splits on 1 or more consecutive whitespaces

    cleaned := make([]string, len(words)) 

    for i, v := range words {
        cleaned[i] = strings.ToLower(v)
    }

    return cleaned
}

