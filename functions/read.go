package functions

import (
	"bufio"
	"fmt"
	"os"
)

// READ function reads a file of ascii characters and returns them in an array of ascii characters
func READ(filename string) []ASCIIART {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening the file:", err)
		return nil
	}
	defer file.Close()

	var art []ASCIIART         // Store the whole ascii art
	var AsciiCharacter ASCIIART // Store the ascii Art character

	scanner := bufio.NewScanner(file)

	for scanner.Scan() { // Read file line by line
		line := scanner.Text() // Save the scanned lines

		if line == "" { // Reached an empty line
			if len(AsciiCharacter) > 0 {
				art = append(art, AsciiCharacter)
				AsciiCharacter = ASCIIART{} // Reset for the next ASCII character
			}
		} else {
			AsciiCharacter = append(AsciiCharacter, line)
		}
	}

	if len(AsciiCharacter) > 0 {
		art = append(art, AsciiCharacter) // Add the last ASCII Art block if it's not empty
	}

	// Check if there were any errors during scanning
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading the art file:", err)
		return nil
	}

	return art
}
