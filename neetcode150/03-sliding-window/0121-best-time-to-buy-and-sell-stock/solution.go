package solution

// 121. Best Time to Buy and Sell Stock (Easy)
// https://leetcode.com/problems/best-time-to-buy-and-sell-stock/
//
// 計算量: O(n) time / O(n) space
func maxProfit(prices []int) int {
	mx := make([]int, len(prices))            // 後ろの最大値用
	mx[len(prices)-1] = prices[len(prices)-1] // 一番後ろは先に入れとく
	for i := len(prices) - 2; i >= 0; i-- {
		mx[i] = max(prices[i], mx[i+1])
	}
	result := 0 // 最大利益入れる用
	for i, p := range prices {
		result = max(result, mx[i]-p) // 高いほうを残す
	}
	return result
}
