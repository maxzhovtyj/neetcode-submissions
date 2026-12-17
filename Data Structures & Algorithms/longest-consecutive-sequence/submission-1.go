func longestConsecutive(nums []int) int {
	set := make(map[int]struct{})
	for _, n := range nums {
		set[n] = struct{}{}
	}

	longest := 0

	for _, n := range nums {
		_, hasLeft := set[n-1]
		if hasLeft {
			continue
		}

		i := n + 1
		l := 1
		for {
			_, ok := set[i]
			if !ok {
				break
			}

			l++
			i++
		}

		longest = max(longest, l)
	}

	return longest
}
