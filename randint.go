package main

import (
	"math/rand"
	"sort"
)

// RandInt 返回 [min, max] 闭区间的整数，含两端。
// 跟标准库的 [0,n) 不一样，命令行里人更习惯说"1 到 100"。
func RandInt(r *rand.Rand, min, max int) int {
	if max < min {
		min, max = max, min
	}
	if max == min {
		return min
	}
	return min + r.Intn(max-min+1)
}

// RandIntN 返回 [0, n) 半开区间，对齐标准库习惯。
func RandIntN(r *rand.Rand, n int) int {
	if n <= 0 {
		return 0
	}
	return r.Intn(n)
}

// RandChoice 从切片里随机挑一个，切片为空返回零值。
func RandChoice[T any](r *rand.Rand, items []T) T {
	var zero T
	if len(items) == 0 {
		return zero
	}
	return items[r.Intn(len(items))]
}

// RandInts 一次生成多个，用同一个源保证互不相关。
func RandInts(r *rand.Rand, min, max, count int) []int {
	out := make([]int, count)
	for i := range out {
		out[i] = RandInt(r, min, max)
	}
	return out
}

// Sort 原地排序，方便需要稳定顺序的场合（比如抽奖结果想按大小排）。
func Sort(nums []int) {
	sort.Ints(nums)
}
