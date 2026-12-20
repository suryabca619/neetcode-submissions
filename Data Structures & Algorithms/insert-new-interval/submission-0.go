func insert(intervals [][]int, newInterval []int) [][]int {
	response := [][]int{}
    for i, interval := range intervals {
		if newInterval[1] < interval[0] {
			response = append(response, newInterval)
			response = append(response, intervals[i:]...)
			return response
		} else if interval[1] < newInterval[0] {
			response = append(response, interval)
		} else {
			newInterval = []int{min(newInterval[0], interval[0]), max(newInterval[1], interval[1])}
		}
	}

	response = append(response, newInterval)
	return response
}
