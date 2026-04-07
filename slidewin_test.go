package main

import (
	"reflect"
	"testing"
)

func TestNewSlidingWindow(t *testing.T) {
	s := NewSlidingWindow(3, "")

	if len(s.Values) != 0 {
		t.Errorf("Expected Sliding Window to be empty, but is %v", len(s.Values))
	}
}

func TestAddDelay(t *testing.T) {
	s := NewSlidingWindow(3, "")

	s.AddDelay(123)

	if !reflect.DeepEqual(s.Values, []float64{123}) {
		t.Errorf("Expected Sliding Window to have [123], but got %v", s.Values)
	}

	s.AddDelay(234)
	s.AddDelay(345)

	if !reflect.DeepEqual(s.Values, []float64{123, 234, 345}) {
		t.Errorf("Expected Sliding Window to have [123, 234, 345], but got %v", s.Values)
	}

	s.AddDelay(456)

	if !contains(s.Values, 456) {
		t.Errorf("Sliding Window should contain 456: %v", s.Values)
	}

	if contains(s.Values, 123) {
		t.Errorf("Sliding Window should not contain 123: %v", s.Values)
	}
}

func TestGetMedian(t *testing.T) {
	results := []float64{-1, 101, 101, 102, 110, 115}

	s := NewSlidingWindow(3, "")
	for i, el := range []float64{100, 102, 101, 110, 120, 115} {
		s.AddDelay(el)
		med := s.GetMedian()

		if med != results[i] {
			t.Errorf("Get median for SlidingWindow=%v should return %v, but returned %v", s.Values, med, results[i])
		}
	}

}

func contains(input []float64, f float64) bool {
	for _, a := range input {
		if a == f {
			return true
		}
	}
	return false
}
