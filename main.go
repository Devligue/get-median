/*
Package main contains solution to getMedian coding assignment from callstats.io

The task was to implement a data structure called SlidingWindow of a known
length (capacity) that will allow adding new values (delays) to it until
the full capacity. Then every next value added will remove the value that
was added at the beginning to maintain the capacity level. This data structure
should not only provide a way to add new values, but also a way to calculate
median from all values that are currently iside of it.

Sliding Window should be tested with data from provided csv files. As
a result of this testing for every test data file a corresponding results file
should be created, containing the calculated medians from every step of passing
data through the Sliding Window.

Finally the time complexity should be specified.

---
Solution author: Krzysztof Dziadowiec (krzysztof.dziadowiec@gmail.com)

This solution is separated into 3 files:
- main.go
	Runs all the test cases.

- slidewin.go
	Implements the SlidingWindow and corresponding functions.

- median.go
	Implements functions necessary to calculate median.

Every important part of code is documented in form of comments, however most of
the time the code is very axiomatic.

Additionaly there are included some tests for slidewin.go and median.go.

Time Complexity:
This solution has the expected time complexity of O(n^2) with O(n^3) worst case.

Explanation:
The process of iterating through all the test data and adding values to the Sliding
Window is already a O(n). On top of that, with every iteration a median is calculated
for all the elements in SW. The median calculation can be implemented in many ways.
The simplest is sort based median which is O(n log n) - because of the sorting. For
this project however, I have implemented a QuickSelect based median algorithm.
QuickSelect is an algorithm that has an average time complexity of O(n) which is very
good, but in some special cases or if we are unlucky with picing pivot points it can
run as slow as O(n^2) which is rather bad. To overcome this there are plenty of algorithms
that can be used to pick better pivot points. For this I have used the Median
of Three algorithm. It is simple enough to not cause any overhead, and effective enough
to greatly reduce possibility of the worst cases happening. The get the total time
complexity we multiply the ones for median with the ones for the values adding and we
get O(n^2) average, with O(n^3) worst case (however small possibility it is).

Improvments:
To improve on this one would have to implement a better median-finding algorithm.
It is possible, and there are articles floating around the web claiming that O(n) median
algorithm is possible. Those algorithms, even mathematically proven to be O(n) might
not be as fast in real world because of huge overhead. There are also algorithms
competitive with quick select median like bimedian. They have the same average O(n) but
might perform better when data is added to already checked set. For this project use 
case it is not particularly something that we need, since we do not want to change
the order of the added values order, and we work on copies.
*/

package main

import (
	"io"
	"log"
	"os"
	"time"
)

const (
	dataDir    = "./data/"
	resultsDir = "./results/"
)

// runTestCase opens data file and passes it through the new instance
// of SlidingWindow. It also measures the time of entire process.
func runTestCase(fileName string, windowCapacity int) {
	startTime := time.Now()

	filePath := dataDir + fileName
	resultsPath := resultsDir + fileName

	// Create new Sliding Window
	s := NewSlidingWindow(windowCapacity, resultsPath)

	// Open test csv data file
	f, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	// io.Copy copies from Reader interface to Writer interface
	// In this case f implements Reader interface and s implements
	// Writer interface.
	io.Copy(s, f)

	elapsedTime := time.Since(startTime)
	log.Printf("Processing data from %s took %s", fileName, elapsedTime)
}

func main() {
	runTestCase("test1.csv", 3)
	runTestCase("test2.csv", 100)
	runTestCase("test3.csv", 1000)
	runTestCase("test4.csv", 10000)
}
