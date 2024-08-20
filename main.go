package main

import (
	"fmt"
	"os"
	ascii "ascii/functions"
)


func main() {
	var userText string

	if len(os.Args) == 2 {
		// If only one argument is provided, it's the user text
		userText = os.Args[1]
	} else {
		// If no command-line arguments, handle input from stdin
		fmt.Print("Enter Text to be Printed: ")
		_, err := fmt.Scanln(&userText) // Read user text from stdin
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}
		// Check if the user text contains valid characters
		if ascii.TextType(userText) == false {
			fmt.Println("Error: Invalid Input")
			return
		}
	}

	// Proceed with reading the ASCII art file and printing the art
	fileName := "standard.txt" // Default file name
	arts := ascii.READ(fileName)    // Read the ASCII art from the file

	// Check if the user text is empty
	if userText == "" {
		return
	}

	// Print the ASCII art for the user text
	ascii.Print(arts, userText)
}
