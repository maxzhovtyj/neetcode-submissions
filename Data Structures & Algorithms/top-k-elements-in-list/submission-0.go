import (
// "slices"
// "cmp"
)

func topKFrequent(nums []int, k int) []int {
	// we need to keep track of element frequencies
	// using hashmap
	// iterate over nums and record frequencies to the map
	// declare output slice
	// iterate over map and select k most frequent elements


	frequencies := make(map[int]int)

	for _, n := range nums {
		frequencies[n] = frequencies[n] + 1
	}

	output := make([]int, 0, len(frequencies))

	for i := 0; i < k; i++ {
		topK := 0
		topV := 0
		for k, v := range frequencies {
			if v > topV {
				topK = k
				topV = v
			}
		}
		output = append(output, topK)
		delete(frequencies, topK)
	}
	
	return output
}
