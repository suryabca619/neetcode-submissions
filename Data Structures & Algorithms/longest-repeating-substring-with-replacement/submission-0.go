func characterReplacement(s string, k int) int {
	l, maxFrequency := 0, 0
	countMap := make(map[byte]int)
	longest := 0
	for r := 0; r < len(s); r++ {
		countMap[s[r]]++
		maxFrequency = max(maxFrequency, countMap[s[r]])
		
		for r - l + 1 - maxFrequency > k {
			countMap[s[l]]--
			l++
		}

		longest = max(longest, r - l + 1)
	}
	return longest
}
