package main

import (
	"fmt"
	"unicode"
)

func main() {
	fmt.Println(ToAlternatingCase("hello world"))
}
func ToAlternatingCase(str string) string {
	result := []rune{}
	for _, char := range str {
		if unicode.IsLower(char) {
			result = append(result, unicode.ToUpper(char))
		} else if unicode.IsUpper(char) {
			result = append(result, unicode.ToLower(char))
		} else {
			result = append(result, char)
		}
	}
	return string(result)
}
