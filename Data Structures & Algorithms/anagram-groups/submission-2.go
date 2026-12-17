func groupAnagrams(strs []string) [][]string {
	group := make(map[string][]string)

	for _, str := range strs {
		key := sortString(str)
		group[key] = append(group[key], str)
	}

	output := make([][]string, 0)

	for _, v := range group {
		output = append(output, v)
	}
	return output
}

func sortString(str string) string {
	chrs := []rune(str)
	sort.Slice(chrs, func (i, j int) bool {
		return chrs[i] < chrs[j]
	})
	return string(chrs)
}
