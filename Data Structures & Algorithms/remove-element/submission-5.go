func removeElement(nums []int, val int) int {
	l, r := 0, len(nums)-1

	for l <= r {
		switch {
			case nums[r] == val: r--
			case nums[l] != val: l++
			default:
				nums[l], nums[r] = nums[r], nums[l]
				l++
				r-- 
		}
	}

	return len(nums[:r+1]) 
}