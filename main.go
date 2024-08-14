package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"regexp"
)

type ASCIIART []string // Asciiart block of strings, each block represents an ASCII character

// Reads file of ASCII characters and returns them in an array of ASCII characters
func READ(filename string) []ASCIIART {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return nil
	}
	defer file.Close()

	var art []ASCIIART         // Store the whole ASCII art
	var AsciiCharcter ASCIIART // Store the ASCII Art character

	scanner := bufio.NewScanner(file)

	for scanner.Scan() { // Read file line by line
		line := scanner.Text() // Save the scanned line

		if line == "" { // Reached an empty line (separator)
			if len(AsciiCharcter) > 0 {
				art = append(art, AsciiCharcter)
				AsciiCharcter = ASCIIART{} // Reset art
			}
		} else {
			AsciiCharcter = append(AsciiCharcter, line)
		}
	}
	if len(AsciiCharcter) > 0 {
		art = append(art, AsciiCharcter) // Add the last ASCII Art block if it's not empty
	}
	return art
}

// Receives given text & ASCII art format and prints the text based on given format
func Print(arts []ASCIIART, text string) {
	// Ensure there is at least one ASCII art block to prevent index errors
	if len(arts) == 0 {
		fmt.Println("No ASCII art available.")
		return
	}

	lines := strings.Split(text, "\n") // Split the text into individual lines based on "\n".
	
	for _, lineText := range lines {
		if lineText == "" {
			fmt.Println() // Print an empty line for visual separation
			continue
		}

		// Iterate over each line of ASCII art
		for line := 0; line < len(arts[0]); line++ {
			for _, char := range lineText {
				artIndex := int(char) - 32 // Calculate the index of the character in the ASCII art slice

				if artIndex >= 0 && artIndex < len(arts) { // Check if index is within bounds
					fmt.Print(arts[artIndex][line])
				} else {
					// Print spaces if the character is not in the ASCII art slice
					for i := 0; i < len(arts[0][line]); i++ {
						fmt.Print(" ")
					}
				}
			}
			fmt.Println() // Move to the next line of ASCII art
		}
	}
}



// Checks if the input is alphanumerical
func textType(userText string) string {
	match, _ := regexp.MatchString(`^[A-Za-z0-9 \{\}\|\~\[\]\\^_ ':;<>?=!@#",\$%&'\(\)\*\+,\-./\n]+$`, userText)
	if match {
		return "true"
	}
	return "false"
}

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
		if textType(userText) == "false" {
			fmt.Println("Error: Invalid Input")
			return
		}
	}

	// Proceed with reading the ASCII art file and printing the art
	fileName := "standard.txt" // Default file name
	arts := READ(fileName)    // Read the ASCII art from the file

	// Check if the user text is empty
	if userText == "" {
		return
	}

	// Print the ASCII art for the user text
	Print(arts, userText)
}
