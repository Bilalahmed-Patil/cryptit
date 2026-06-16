package encrypt

func Nimbus(str string) string {
	encryptedStr := ""
	for _, char := range str {
		asciiValue := int(char)
		character := string(asciiValue + 3) // Shift ASCII value by 3
		encryptedStr += character
	}
	return encryptedStr

}