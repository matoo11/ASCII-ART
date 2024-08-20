package ascii
import ("bufio"
"fmt"
"os")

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
