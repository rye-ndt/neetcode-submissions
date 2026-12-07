func binarySearch(num int, sl []int) int {
	l, r := 0, len(sl)-1

	for l <= r {
		fmt.Println(l,r,sl[l],sl[r])
		if num > sl[r] {
			return r+1
		}

		if num < sl[l] {
			return l
		}

		m := (l + r) / 2 

		if sl[m] == num { return m }

		if sl[m] > num {
			r = m - 1
		}

		if sl[m] < num {
			l = m + 1
		}
	}


	return r
}

func sortArray(nums []int) []int {
	result := []int{nums[0]}

	for i := 1; i < len(nums); i++ {
		cur, prev, smallest := nums[i], result[i-1], result[0]


		if cur >= prev { 
			result = append(result, cur)
			continue
		}

		if cur <= smallest {
			result = append([]int{cur}, result...)
			continue
		}

		if cur > smallest && cur < prev {
			index := binarySearch(cur, result)
			result = append(result[:index], append([]int{cur}, result[index:]...)...)
		}
	}

	return result
}
