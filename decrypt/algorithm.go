package decrypt

func Nimbus(str string) string {
	decryptedStr := ""
	for _, char := range str {
		asciiValue := int(char)
		character := string(asciiValue - 3) // Shift ASCII value back by 3
		decryptedStr += character
	}
	return decryptedStr
}