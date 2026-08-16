package main

import (
	"flag"
	"fmt"
	"math/rand"
)

func main() {
	minV := flag.Int("min", 1, "最小值（含）")
	maxV := flag.Int("max", 100, "最大值（含）")
	n := flag.Int("n", 1, "生成几个数")
	seed := flag.Int64("seed", 0, "随机种子，给一样的种子结果可复现；0 表示用时间")
	sortOut := flag.Bool("sort", false, "升序排列后再输出")
	flag.Parse()

	var r *rand.Rand
	if *seed == 0 {
		r = rand.New(rand.NewSource(rand.Int63()))
	} else {
		r = rand.New(rand.NewSource(*seed))
	}

	nums := RandInts(r, *minV, *maxV, *n)
	if *sortOut {
		Sort(nums)
	}
	for _, v := range nums {
		fmt.Println(v)
	}
}
