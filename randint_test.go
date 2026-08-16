package main

import (
	"math/rand"
	"testing"
)

func TestRandIntRange(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 1000; i++ {
		v := RandInt(r, 5, 10)
		if v < 5 || v > 10 {
			t.Fatalf("out of range: %d", v)
		}
	}
}

func TestRandIntSwap(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	// min>max 也能正确返回闭区间
	v := RandInt(r, 10, 5)
	if v < 5 || v > 10 {
		t.Fatalf("swapped range broken: %d", v)
	}
}

func TestRandIntEqual(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	if RandInt(r, 7, 7) != 7 {
		t.Fatal("min==max should return that value")
	}
}

func TestRandChoice(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	items := []string{"a", "b", "c"}
	for i := 0; i < 100; i++ {
		if c := RandChoice(r, items); c != "a" && c != "b" && c != "c" {
			t.Fatalf("bad choice: %q", c)
		}
	}
	var empty []int
	if RandChoice(r, empty) != 0 {
		t.Fatal("empty choice should return zero")
	}
}

func TestSeedReproducible(t *testing.T) {
	a := RandInts(rand.New(rand.NewSource(42)), 1, 100, 5)
	b := RandInts(rand.New(rand.NewSource(42)), 1, 100, 5)
	for i := range a {
		if a[i] != b[i] {
			t.Fatal("same seed should give same sequence")
		}
	}
}
