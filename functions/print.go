package ascii
import ("fmt"
"strings")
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