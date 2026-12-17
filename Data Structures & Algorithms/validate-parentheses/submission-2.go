func isValid(s string) bool {
    stack := make([]rune, 0)
	closeToOpen := map[rune]rune{')': '(', '}': '{', ']': '['}
	for _, chr := range s {
		if open, ok := closeToOpen[chr]; ok {
			if (len(stack) == 0) {
				return false
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if top != open {
				return false
			}
		} else {
			stack = append(stack, chr)
		}
	}
	return len(stack) == 0
}

