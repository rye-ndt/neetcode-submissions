func majorityElement(nums []int) int {
    candidate, live := 0, 0 

	for _, n := range nums {
		if live == 0 {
			candidate = n 
			live++
			continue 
		}

		if n == candidate {
			live++ 
		} else {
			live--
		}
	}

	return candidate
}