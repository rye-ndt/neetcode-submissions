func sortColors(nums []int) {
	low, mid, high := 0, 0, len(nums)-1

	for mid <= high {
		switch nums[mid] {
			case 0:
				nums[mid], nums[low] = nums[low], nums[mid]
				low++
				mid++
			case 1:
				mid++
			case 2:
				nums[mid], nums[high] = nums[high], nums[mid]
				high--
		}
	}
}