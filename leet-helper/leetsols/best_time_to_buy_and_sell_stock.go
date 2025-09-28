package leetsols

import (
	"fmt"
)

// maxProfit function returns the maximum possible profit from a single transaction
// of buying and selling a stock.
func maxProfit(prices []int) int {
	if len(prices) < 2 {
		return 0
	}

	minPrice := prices[0]
	maxProfit := 0

	for i := 1; i < len(prices); i++ {
		if prices[i] < minPrice {
			// update the minimum price if we find a lower price
			minPrice = prices[i]
		} else if prices[i]-minPrice > maxProfit {
			// update the maximum profit if the current profit is higher
			maxProfit = prices[i] - minPrice
		}
	}

	return maxProfit
}

func main() {
	prices := []int{7, 1, 5, 3, 6, 4}
	fmt.Println(maxProfit(prices)) // Output: 5
}
