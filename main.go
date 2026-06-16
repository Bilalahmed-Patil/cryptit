package main

import (
	"fmt"
	"github.com/Bilalahmed-Patil/cryptit/encrypt"
	"github.com/Bilalahmed-Patil/cryptit/decrypt"
)

func main() {
	encryptedStr := encrypt.Nimbus("Hello, World!")
	fmt.Println(encryptedStr)
	decryptedStr := decrypt.Nimbus(encryptedStr)
	fmt.Println(decryptedStr)
}