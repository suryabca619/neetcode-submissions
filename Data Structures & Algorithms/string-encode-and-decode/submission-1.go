type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var encoded string

	for _, str := range strs {
		encoded += strconv.Itoa(len(str)) + string('#') + str
	}

	return encoded
}

func (s *Solution) Decode(encoded string) []string {
	decodedStrs, i := []string{}, 0
	encodedRunes := []rune(encoded)
	for i < len(encodedRunes) {
		j := i
		for encodedRunes[j] != '#' {
			j++
		}
		length, _ := strconv.Atoi(string(encodedRunes[i:j]))
		decodedStrs = append(decodedStrs, string(encodedRunes[j+1:j+length+1]))
		i = j+length+1
	}
	return decodedStrs
}
