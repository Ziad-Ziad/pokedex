package main

import (
	// "fmt"

	"strings"
)

func main() {



}


func cleanInput(text string) []string {
    words := strings.Fields(text)

    cleaned := make([]string, len(words))

    for i, v := range words {
        cleaned[i] = strings.ToLower(v)
    }

    return cleaned
}

