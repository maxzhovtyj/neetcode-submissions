import (
	"slices"
)

func groupAnagrams(strs []string) [][]string {
	// declare a hashtable
	// where the key is a sorted string
	// and the value is an array of anagrams in the original representation
	// go through hashtable and floor it to the array of arrays


	hashtable := make(map[string][]string)

	for _, s := range strs {
		key := []byte(s)
		slices.Sort(key)
		k := string(key)

		_, ok := hashtable[k]
		if ok {
			hashtable[k] = append(hashtable[k], s)
			continue
		}

		hashtable[k] = []string{s}

		// act : []string{"act", "cat"}
		// stop: []string{"stop", "pots", "tops"}
	}

	result := make([][]string, 0, len(hashtable))

	for _, sl := range hashtable {
		result = append(result, sl)
	}

	return result
}
