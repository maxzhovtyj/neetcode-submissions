func threeSum(nums []int) [][]int {
	// O (logn)
	slices.Sort(nums)

	// [-1,-1,-4,0,1,2]

	// -1 -1 2 +++
	// -1 -4 2
	// -1 0 2
	// -1 0 1 +++
	// 

	var res [][]int

	for i, n := range nums {
		if n > 0 {
			continue
		}

		if i > 0 {
			if slices.Contains(nums[:i], n)	{
				continue
			}
		}
		left := i+1
		right := len(nums)-1

		for ;left < right; {
			
			if n + nums[left] + nums[right] > 0 {
				right--
			} else if n + nums[left] + nums[right] < 0 {
				left++
			} else {
				
				res = append(res, []int{n, nums[left], nums[right]})
				l := left
				left++
				for left <= len(nums) - 1 && (n == nums[left] || nums[left] == nums[l]) {
					left++
				}
			}
		}
	}

	return res
}
