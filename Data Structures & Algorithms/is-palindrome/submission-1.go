func isPalindrome(s string) bool {
	str := strings.ToLower(s)

	var newStr string
	for _, chr := range str {
		if ('a' <= chr && chr <= 'z') || ('0' <= chr && chr <= '9') {
			newStr += string(chr)
		}
	}

	return newStr == reverse(newStr)
}

func reverse(s string) string{
	chrsRunes := []rune(s)
	length := len(chrsRunes)
	for i := 0; i < length/2; i++ {
		chrsRunes[i], chrsRunes[length-i-1] = chrsRunes[length-i-1], chrsRunes[i]
	}
	return string(chrsRunes)
}