func isPalindrome(s string) bool {
	runes := []rune(strings.ToLower(s))
	i, j := 0, len(runes)-1

	for i < j {
		for i < j && !isValidChr(runes[i]) {
			i++
		}

		for i < j && !isValidChr(runes[j]) {
			j--
		}

		if runes[i] != runes[j] {
			return false
		}
		i++
		j--
	}
	return true
}

func isValidChr(chr rune) bool {
	return ('a' <= chr && chr <= 'z') || ('0' <= chr && chr <= '9')
}
