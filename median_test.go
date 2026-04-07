package main

import (
	"testing"
)

func TestQuickMedianFloat64s(t *testing.T) {
	odd := []float64{1, 2, 3, 4, 5}
	oddResult := 3.0
	oddMedian, _ := QuickMedianFloat64s(odd)

	if oddMedian != oddResult {
		t.Errorf("Median of %v should be %v, but is %v", odd, oddResult, oddMedian)
	}

	even := []float64{1, 2, 3, 4, 5, 6}
	evenResult := 3.5
	evenMedian, _ := QuickMedianFloat64s(even)

	if evenMedian != evenResult {
		t.Errorf("Median of %v should be %v, but is %v", even, evenResult, evenMedian)
	}
}

