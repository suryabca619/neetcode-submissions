func lengthOfLongestSubstring(s string) int {
	longest := 0
	set := make(map[rune]bool)
	i := 0
	runes := []rune(s)
	for _, chr := range runes {
		for set[chr] {
			delete(set, runes[i])
			i++
		}
		set[chr] = true
		longest = max(len(set), longest)
	}
	return longest
}
