package main

import (
	"errors"
	"math"
	"sort"
)

func copySliceFloat64s(a []float64) []float64 {
	b := make([]float64, len(a))
	copy(b, a)
	return b
}

// MedianFloat64s is a standard sort-based median algorithm.
// It is not used in this solution but was used for reference and testing.
func MedianFloat64s(a []float64) (median float64, err error) {
	a = copySliceFloat64s(a)
	sort.Float64s(a)
	l := len(a)
	if l == 0 {
		return math.NaN(), errors.New("Empty input")
	} else if l%2 == 1 {
		return a[l/2], nil
	}
	return 0.5 * (a[l/2-1] + a[l/2]), nil
}

// QuickMedianFloat64s is a median-finding algorithm based on Quick Select.
func QuickMedianFloat64s(input []float64) (median float64, err error) {
	c := copySliceFloat64s(input)
	l := len(c)
	if l == 0 {
		return math.NaN(), errors.New("Empty input")
	} else if l%2 == 1 {
		quickSelect(sort.Float64Slice(c), l/2)
		return c[l/2], nil
	} else {
		quickSelect(sort.Float64Slice(c), (l/2)-1)
		m := c[(l/2)-1]
		quickSelect(sort.Float64Slice(c), l/2)
		n := c[l/2]
		return 0.5 * (m + n), nil
	}
}

func insertionSort(input sort.Interface, first, last int) {
	for i := first + 1; i <= last; i++ {
		for j := i; j > 0 && input.Less(j, j-1); j-- {
			input.Swap(j, j-1)
		}
	}
}

// medianOfThree sorts the first, middle and last elements
func medianOfThree(input sort.Interface, first, last int) int {
	mid := first + (last-first)/2
	if input.Less(last, first) {
		input.Swap(last, first)
	}
	if input.Less(mid, first) {
		input.Swap(mid, first)
	}
	if input.Less(last, mid) {
		input.Swap(last, mid)
	}
	return mid
}

// partition arranges data so that all values on left of pivot are smaller
// than pivot, and all values on right of pivot are bigger
func partition(input sort.Interface, first, last, pivotIndex int) int {
	// Move pivot to beginning
	input.Swap(first, pivotIndex)
	// Initialize start indexes for left and right
	i := first + 1
	j := last
	// Do until our indexes meet
	for i <= j {
		// Find first element from left that is smaller than pivot value
		for i <= last && input.Less(i, first) {
			i++
		}
		// Find first element from right that is greater than pivot value
		for j >= first && input.Less(first, j) {
			j--
		}
		// Swap those elements
		if i <= j {
			input.Swap(i, j)
			i++
			j--
		}
	}
	// Move pivot back in the correct place
	input.Swap(first, j)

	return j
}

// quickSelect is a implementation of Quick Select algorithm with the
// Median of Three algorithm for picking the good pivot points.
func quickSelect(input sort.Interface, k int) {
	left := 0
	right := input.Len() - 1

	for {
		// Simply sort the small ranges
		if right-left <= 10 {
			insertionSort(input, left, right)
			return
		}

		// Use Median of Three algorithm to lower the chance of picking
		// bad pivots. Particularly helpful if input data is already sorted.
		pivotIndex := medianOfThree(input, left, right)

		// Partition the data
		pivotIndex = partition(input, left, right, pivotIndex)

		if k == pivotIndex {
			return
		} else if k < pivotIndex {
			right = pivotIndex - 1
		} else {
			left = pivotIndex + 1
		}
	}
}
