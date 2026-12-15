func maxProfit(prices []int) int {
	total := 0

	for i := 0; i < len(prices)-1; i++ {
		cur, next := prices[i], prices[i+1]

		if next - cur > 0 {
			total += next - cur
		}
	}

	return total
}
