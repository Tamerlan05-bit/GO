package piscine

func CanJump(nums []uint) bool {
	if len(nums) == 0 {
		return false
	}
	if len(nums) == 1 {
		return true
	}

	pos := 0
	for pos < len(nums)-1 {
		step := nums[pos]
		if step == 0 {
			return false
		}
		pos += int(step)
	}

	return pos == len(nums)-1
}
