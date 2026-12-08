// 0 0 0 1 1 1 1 1 1 2 2 2 2 2

func sortColors(nums []int) {
    first1, first2 := -1, -1 

	for i := 0; i < len(nums); i++ {
		cur := nums[i]

		fmt.Println("cur", cur)

		switch cur {
			case 0:
				if first1 != -1 {
					fmt.Println("swapping with index", first1)
					nums[first1], nums[i] = nums[i], nums[first1]
					first1++
					i--
				} else if first2 != -1 {
					fmt.Println("swapping with index", first2)
					nums[first2], nums[i] = nums[i], nums[first2]
					first2++
					i--
				}

			case 1:
				if i > first2 && first2 > -1 {
					nums[first2], nums[i] = nums[i], nums[first2]
					if first1 == -1 { first1 = first2 }
					first2++
				}

				if first1 == -1 { first1 = i }

			case 2:
				if first2 == -1 { first2 = i }

		}

		fmt.Println(nums)
	}
}
