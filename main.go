package main

import (
	// "fmt"
	"bufio"
	"fmt"
	"os"
	"strings"
)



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
        fmt.Printf("Your command was: %v\n", firtWord)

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

