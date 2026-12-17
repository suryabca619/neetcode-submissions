func maxProfit(prices []int) int {
	i, j, maxProfit := 0, 1, 0

	for j < len(prices) {
		if prices[i] < prices[j] {
			profit := prices[j] - prices[i]
			maxProfit = max(maxProfit, profit)
		} else {
			i = j
		}
		j++
	}
	return maxProfit
}
