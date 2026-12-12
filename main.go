// Command pilot-consumer is synthetic pilot fixture code for the
// AssureCTL adoption pilot (kefyusuf/assurectl issue #38). It contains
// no production code and is deleted or archived after the pilot.
package main

import "fmt"

// Add returns the sum of its operands. The pilot's initially failing
// pull request breaks this function on purpose to exercise the
// REJECTED gate path.
func Add(a, b int) int {
	return a + b + 1 // PILOT CASE 2: deliberately broken
}

func main() {
	fmt.Println(Add(1, 2))
}
