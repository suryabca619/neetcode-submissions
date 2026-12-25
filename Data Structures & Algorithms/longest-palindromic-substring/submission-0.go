func longestPalindrome(s string) string {
	var resIndex int
	var resLength int
    for i := 0; i < len(s); i++ {

		l, r := i, i

		for l >= 0 && r < len(s) && s[l] == s[r] {
			if r-l+1 > resLength {
				resIndex = l
				resLength = r-l+1
			}
			l--
			r++
		}

		l, r = i, i+1

		for l >= 0 && r < len(s) && s[l] == s[r] {
			if r-l+1 > resLength {
				resIndex = l
				resLength = r-l+1
			}
			l--
			r++
		}

	}
	return s[resIndex:resIndex+resLength]
}
