func binarySearch(num int, sl []int) int {
	l, r := 0, len(sl)-1

	for l <= r {
		if num > sl[r] { return r+1 }
		if num < sl[l] { return l }

		m := (l + r) / 2 

		switch {
			case sl[m] == num: return m
			case sl[m] > num: r = m - 1
			case sl[m] < num: l = m + 1
		}
	}

	return r
}

func sortArray(nums []int) []int {
	result := []int{nums[0]}

	for i := 1; i < len(nums); i++ {
		switch {
			case nums[i] >= result[i-1]: result = append(result, nums[i])
			case nums[i] <= result[0]: result = append([]int{nums[i]}, result...)
			default: 
				index := binarySearch(nums[i], result)
				result = append(result[:index], append([]int{nums[i]}, result[index:]...)...)
		}
	}

	return result
}