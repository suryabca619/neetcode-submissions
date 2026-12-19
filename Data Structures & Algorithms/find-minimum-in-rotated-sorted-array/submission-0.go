func findMin(nums []int) int {
	l, r := 0, len(nums)-1
	minimum := nums[l]
	for l <= r {
		if nums[l] < nums[r] {
			minimum = min(nums[l], minimum)
			break
		}

		m := l + (r - l)/2
		minimum = min(nums[m], minimum)
		if nums[l] <= nums[m] {
			l = m + 1
		} else {
			r = m - 1
		}
	}
	return minimum
}
