func productExceptSelf(nums []int) []int {
	// 1.
	// the straight forward approach would be:
	// for each element in the array iterate over array multiplying all elements
	// except the current element
	// O(n^2)
// var output []int
// 	for i := range nums {
// 		product := 1
// 		for j, m := range nums {
// 			if i == j {
// 				continue
// 			}
// 			product *= m
// 		}
// 		output = append(output, product)
// 	}
// 	return output

	product := 1
	for _, n := range nums {
		product *= n
	}
	var res []int
	for i, n := range nums {
		if n == 0 {
			product := 1
			for j, m := range nums {
				if j == i {
					continue
				}
				product *= m
			}
			res = append(res, product)
			continue
		}
		res = append(res, product / n)
	}
	return res
}
