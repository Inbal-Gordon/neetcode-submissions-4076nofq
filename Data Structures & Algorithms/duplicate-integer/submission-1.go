func hasDuplicate(nums []int) bool {
	countMap := make(map[int]int)
	for _, num := range nums {
		if countMap[num] > 0 {
			return true
		} else {
			countMap[num] += 1
		}
	}
	return false
}
