package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"ascii/functions" 
)

func main() {
	reader := bufio.NewReader(os.Stdin) // Create a reader to read input from the user
	var Input string                 // Variable to store the user text
	var err error                       // Variable to store any errors
	
	// Check how many arguments are provided
	if len(os.Args) == 2 {
		// If one argument is given, use it as user text
		Input = os.Args[1]
	} else {
		// If no arguments, get input from the user
		fmt.Print("Enter Text: ")
		Input, err = reader.ReadString('\n') // Read user text from input
		if err != nil {
			// Print error message if there is a problem reading input
			fmt.Println("Error reading the input:", err)
			return
		}
		Input = strings.TrimSpace(Input) // Remove any extra newlines from the text

		// Check if the user text is valid
		if !functions.TextHandle(Input) {
			fmt.Println("Error: Invalid Input")
			return
		}
	}

	// Define the file name for ASCII art
	fileName := "standard.txt" // File name for ASCII art
	arts := functions.READ(fileName) // Read the ASCII art from the file

	// If user text is empty, do nothing
	if Input == "" {
		return
	}
	
	// Print the ascii art based on the user text
	functions.Print(arts, Input)
}