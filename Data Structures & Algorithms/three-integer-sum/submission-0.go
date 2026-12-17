func threeSum(nums []int) [][]int {
	output := [][]int{}
    sort.Ints(nums)

	for i, num := range nums {

		if num > 0 {
			break
		}

		if i > 0 && nums[i-1] == num {
			continue
		}

		j, k := i+1, len(nums)-1

		for j < k {
			sum := num + nums[j] + nums[k]
			if sum == 0 {
				output = append(output, []int{num, nums[j], nums[k]})
				j++
				k--
				for j < k && nums[j] == nums[j-1]{
					j++
				}
			} else if sum > 0 {
				k--
			} else if sum < 0 {
				j++
			}
		}
		

	}

	return output
}
