package functions

import (
	"fmt"
	"strings"
)

// print receives given text and ascii art format and prints the text based on the given format
func Print(arts []ASCIIART, text string) {
	lines := strings.Split(text, "\\n") // split the text into individual lines based on the "\n"

	// go through each line of the input text
	for _, lineText := range lines {
		if lineText == "" { // if the current line is empty, print a new line
			fmt.Println()
			continue
		}

		// go through each line of the ascii art representation
		for line := 0; line < len(arts[0]); line++ {
			// go through each character in the current line of text
			for _, char := range lineText {
				if char >= 32 && char <= 126 { // check if the character is within the printable ascii range
					artIndex := char - 32           // calculate the index of the character in the ascii art slice
					fmt.Print(arts[artIndex][line]) // print the corresponding line of ascii art for the character
				} else {
					// if the character is not printable, print spaces
					for i := 0; i < len(arts[0][line]); i++ {
						fmt.Print(" ")
					}
				}
			}
			// move to the next line after printing all characters in the current line of ascii art
			fmt.Println()
		}
	}
}
