func longestConsecutive(nums []int) int {
	set := make(map[int]bool)
	for _, v := range nums {
		set[v] = true
	}
	longest := 0
	for _, num := range nums {
		
		if set[num-1] {
			continue
		}
		seqLength := 1
		for {
			if set[num+seqLength] {
				seqLength++
			} else {
				break
			}
		}

		if seqLength > longest {
			longest = seqLength
		}
	}
	return longest
}
