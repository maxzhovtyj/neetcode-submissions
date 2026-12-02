import (
	"slices"
)

func twoSum(nums []int, target int) []int {
	set := make(map[int]int)
	for i, n := range nums {
		desired := target - n
		j, ok := set[desired]
		if ok {
			res := []int{i,j}
			slices.Sort(res)
			return res
		}
		set[n] = i
	}
	return nil
}
