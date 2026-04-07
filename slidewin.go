package main

import (
	"log"
	"os"
	"strconv"
	"strings"
)

// SlidingWindow is a data structure that holds only up to a defined amount (capacity)
// of added elements. After capacity is reached every next added element will force
// the oldest one to be removed. This data structure uses a slice of float64s as
// its core. The slice capacity is equal to the SlidingWindow capacity. New elements
// added to SW are written to the slice in circular fashion - after reaching full
// capacity every new element will override the oldest one.
type SlidingWindow struct {
	// capacity is max number of elements that Sliding Window keeps
	capacity int
	// Values holds all items currently in the Sliding Window
	Values []float64
	// tail keeps track of where the most recent item in values is
	tail int
	// resultsFile is the path to file that medians will be written to
	resultsFile string
}

func NewSlidingWindow(capacity int, resultsFile string) *SlidingWindow {
	s := new(SlidingWindow)
	s.capacity = capacity
	s.Values = make([]float64, 0, capacity)
	s.tail = 0
	s.resultsFile = resultsFile

	return s
}

func (s *SlidingWindow) AddDelay(d float64) {
	// The slice must be expanded if it was below capacity
	if len(s.Values) < (s.capacity) {
		s.Values = s.Values[:(len(s.Values) + 1)]
	}
	s.Values[s.tail] = d
	// Point tail to next position in slice
	// Reaching end of slice will reset iteration to first element
	s.tail = (s.tail + 1) % s.capacity
}

func (s *SlidingWindow) GetMedian() float64 {
	// Return -1 if there is 0 or 1 values
	if len(s.Values) < 2 {
		return -1
	}
	median, err := QuickMedianFloat64s(s.Values)
	if err != nil {
		log.Fatal(err)
	}
	return median
}

// Write makes SlidingWindow implement a Writer interface
func (s *SlidingWindow) Write(bs []byte) (int, error) {
	n := 0
	f, err := os.Create(s.resultsFile)
	if err != nil {
		return n, err
	}
	defer f.Close()

	for _, record := range strings.Split(string(bs), "\n") {
		v, err := strconv.ParseFloat(strings.TrimSpace(record), 64)
		if err != nil {
			// record was unparsable
			log.Println("Skipping value:", err)
			continue
		}
		s.AddDelay(v)
		medianString := strconv.FormatFloat(s.GetMedian(), 'f', -1, 64)
		f.WriteString(medianString + "\r\n")
		n++
	}
	return n, nil
}
