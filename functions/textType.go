package ascii

// Checks if the input is alphanumerical
func TextType(userText string) bool {
for _, letter:=range userText{
if letter<32 || letter >126 {
	return false
}
}
return true
}
