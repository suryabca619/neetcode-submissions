func twoSum(nums []int, target int) []int {
    seen := make(map[int]int)

	for i, num := range nums {
		rem := target - num
		if remI, ok := seen[rem]; ok {
			return []int{remI, i}
		}
		seen[num] = i
	}
	return []int{}
}
