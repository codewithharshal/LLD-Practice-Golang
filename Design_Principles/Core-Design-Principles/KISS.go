package main

// Before (violates KISS — overengineered):
//
/**

 import "fmt"

 // Unnecessary abstraction layers for a simple even/odd check
 type Checker interface {
	Check(n int) Result
 }

 type Result interface {
	String() string
 }

 type checkResult struct {
	value string
 }

 func (r checkResult) String() string {
	return r.value
 }

 type EvenOddCheckerFactory struct{}

 func (f EvenOddCheckerFactory) CreateChecker() Checker {
	return evenOddChecker{}
 }

 type evenOddChecker struct{}

 func (c evenOddChecker) Check(n int) Result {
	if n%2 == 0 {
		return checkResult{value: "even"}
	}
	return checkResult{value: "odd"}
 }

 func main() {
	factory := EvenOddCheckerFactory{}
	checker := factory.CreateChecker()
	result := checker.Check(4)
	fmt.Println(result.String())
 }
*/

// After (follows KISS):
/**
 * package main

 import "fmt"

 func IsEven(n int) bool {
	return n%2 == 0
 }

 func main() {
	n := 4
	if IsEven(n) {
		fmt.Println("even")
	} else {
		fmt.Println("odd")
	}
 }
 *
*/
