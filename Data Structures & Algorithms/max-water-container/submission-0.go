type box struct {
	x int
	y int
	area int
}

func maxArea(heights []int) int {
	left := 0
	right := len(heights) - 1 
	var bestBox box
	for ;left < right; {
		x, y := heights[left], heights[right]
		width := right - left
		height := min(x, y)
		area := width * height
		if area > bestBox.area {
			bestBox.area = area
			continue
		}

		if x > y {
			right--
		} else {
			left++
		}
	}
	return bestBox.area
}
