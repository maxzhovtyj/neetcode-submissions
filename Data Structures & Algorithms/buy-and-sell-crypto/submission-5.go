func maxProfit(prices []int) int {
	// sorted := append([]int{}, prices...)
	// slices.Sort(sorted)

	// profit := 0
	// for _, buy := range sorted {
	// 	started := false
	// 	for _, sell := range prices {
	// 		if buy == sell {
	// 			started = true
	// 		}

	// 		if started && sell-buy > profit  {
	// 			profit = sell-buy
	// 		}
	// 	}
	// }	

	var buy, sell, maxProfit int
	for i, j := 0, 1; i < len(prices) && j < len(prices); {
		buy = prices[i]
		sell = prices[j]
	
		profit := sell - buy
		if profit > maxProfit {
			maxProfit = profit
			j++
			continue
		}

		if sell < buy {
			i = j
		}
		j++
	}

	return maxProfit
}
