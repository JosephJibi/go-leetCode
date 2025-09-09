package main

import (
	"fmt"
	"strings"
)

func main() {
	/**
	 * Loop through the string
	 * Push to a array for each character upto them, if the character is not duplicated.
	 *
	 * input: abcabcbb
	 * output: 3
	 **/

	getLongestSubStringLength("abcabcbb")

}

func getLongestSubStringLength(mainString string) int {
	subStrings := []string{}

	for _, charRune := range mainString {
		lastSubStringIndex := len(subStrings)
		char := fmt.Sprintf("%c", charRune)

		if lastSubStringIndex == 0 {
			subStrings = append(subStrings, char)
			continue
		}

		lastSubString := subStrings[lastSubStringIndex-1]

		// if char in subString
		indexOfCharInSubString := strings.Index(lastSubString, char)
		// Handle not repeated
		if indexOfCharInSubString == -1 {
			subStrings[lastSubStringIndex-1] = lastSubString + char
			continue
		}

		// Handle repeated
		stringAfterChar := lastSubString[indexOfCharInSubString+1:]
		subStrings = append(subStrings, stringAfterChar+char)

	}

	longestSubString := ""
	for _, subString := range subStrings {
		if len(longestSubString) <= len(subString) {
			longestSubString = subString
		}
	}

	fmt.Printf("subStrings: %v, longestSubString: %v, lenght of longest sub string: %v\n", subStrings, longestSubString, len(longestSubString))

	return len(longestSubString)

}
