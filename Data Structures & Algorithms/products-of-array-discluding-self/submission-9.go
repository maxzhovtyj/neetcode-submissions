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

	// product := 1
	// for _, n := range nums {
	// 	product *= n
	// }
	// var res []int
	// for i, n := range nums {
	// 	if n == 0 {
	// 		product := 1
	// 		for j, m := range nums {
	// 			if j == i {
	// 				continue
	// 			}
	// 			product *= m
	// 		}
	// 		res = append(res, product)
	// 		continue
	// 	}
	// 	res = append(res, product / n)
	// }
	// return res

	res := make([]int, len(nums))
	for i := range nums {
		res[i] = 1
	}

	prefix := 1
	// [2 2 3 4]
	// [2 ]

	// [24 12 8 6]

	// [1 1 2 6]
	// [24 12 8 6]

	// [a b c d]
	// [a, a, a*b, a*b*c]
	// [b*c*d,a*c*d,a*b*d,a*b*c]
	for i, n := range nums {
		res[i] = prefix
		prefix *= n 
	}


	postfix := 1
	for i := len(nums)-1; i >= 0; i-- {
		res[i] *= postfix
		postfix *= nums[i]
	}
	
	// [1 1 2 6] 
	// 6, 
	return res
}
