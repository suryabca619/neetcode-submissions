func productExceptSelf(nums []int) []int {
	prefix, suffix := make([]int, len(nums)), make([]int, len(nums))
	prefix[0] = 1
	suffix[len(nums) - 1] = 1

	for i := 1; i < len(nums); i++ {
		prefix[i] = prefix[i - 1] * nums[i - 1]
	}

	for j := len(nums) - 2; j >= 0; j-- {
		suffix[j] = suffix[j + 1] * nums[j + 1]
	}

	output := make([]int, len(nums))
	for i, _ := range nums {
		output[i] = prefix[i] * suffix[i]
	}

	return output
}
