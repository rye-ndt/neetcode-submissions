func majorityElement(nums []int) []int {
	a, b, countA, countB := -1, -1, 0, 0 

	for i := 0; i < len(nums); i++ {
		cur := nums[i]

		switch {
			case cur == a: countA++ 
			case cur == b: countB++ 
			case countA == 0: 
				a = cur
				countA = 1
			case countB == 0:
				b = cur 
				countB = 1
			default: countA--; countB--
		}
	}

	countA, countB = 0, 0

	for _, cur := range nums {
		switch cur {
			case a: countA++
			case b: countB++
		}
	}

	result := []int{}

	if countA > len(nums)/3 { result = append(result, a) }
	if countB > len(nums)/3 { result = append(result, b) }

	return result
}
