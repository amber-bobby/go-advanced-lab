package main

import (
	"errors"
	"fmt"
	"math"
	"os"
)

func main() {
	ExploreProcess()

	fact, _ := Factorial(5)
	fmt.Printf("Factorial(5) = %d\n", fact)
}

func Factorial(n int) (int, error) {
	if n < 0 {
		return 0, errors.New("factorial is not defined for negative numbers")
	}
	if n == 0 {
		return 1, nil
	}
	result := 1
	for i := 1; i <= n; i++ {
		result *= i
	}
	return result, nil
}

func IsPrime(n int) (bool, error) {
	if n < 2 {
		return false, errors.New("prime check requires number >= 2")
	}
	limit := int(math.Sqrt(float64(n)))
	for i := 2; i <= limit; i++ {
		if n%i == 0 {
			return false, nil
		}
	}
	return true, nil
}

func Power(base, exponent int) (int, error) {
	if exponent < 0 {
		return 0, errors.New("negative exponents not supported")
	}

	result := 1
	for i := 0; i < exponent; i++ {
		result *= base
	}
	return result, nil
}

func MakeCounter(start int) func() int {

	count := start
	return func() int {
		count++
		return count
	}
}

func MakeMultiplier(factor int) func(int) int {

	return func(x int) int {
		return x * factor
	}
}

func MakeAccumulator(initial int) (func(int), func(int), func() int) {

	acc := initial

	add := func(x int) {
		acc += x
	}

	subtract := func(x int) {
		acc -= x
	}

	get := func() int {
		return acc
	}

	return add, subtract, get
}

func Apply(nums []int, operation func(int) int) []int {

	result := make([]int, len(nums))
	for i, v := range nums {
		result[i] = operation(v)
	}
	return result

}

func Filter(nums []int, predicate func(int) bool) []int {
	var result []int
	for _, v := range nums {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

func Reduce(nums []int, initial int, operation func(int, int) int) int {
	accumulator := initial
	for _, v := range nums {
		accumulator = operation(accumulator, v)
	}
	return accumulator
}

func Compose(f func(int) int, g func(int) int) func(int) int {
	return func(x int) int {
		return f(g(x))
	}
}

func ExploreProcess() {
	fmt.Println("=== Process Information ===")

	// 1. Process ID (PID): A unique identifier assigned by the OS to this running program.
	// It allows the OS to manage resources and signaling for this specific process.
	fmt.Printf("Current Process ID: %d\n", os.Getpid())

	// 2. Parent PID (PPID): The ID of the process that started this one (e.g., your terminal shell).
	fmt.Printf("Parent Process ID: %d\n", os.Getppid())

	// 3. Create a slice
	data := []int{1, 2, 3, 4, 5}

	// 4. Print Memory Addresses
	// &data is the address of the slice header struct (pointer, len, cap) on the stack.
	fmt.Printf("Memory address of slice: %p\n", &data)

	// &data[0] is the address of the actual underlying array's first element (usually on the heap).
	// These are different because the slice header points TO the array.
	fmt.Printf("Memory address of first element: %p\n", &data[0])

	// 5. Process Isolation Explanation
	fmt.Println("Note: Other processes cannot access these memory addresses due to process isolation.")
	fmt.Println("The OS provides each process with its own virtual memory space.")
}
func DoubleValue(x int) {
	x = x * 2
}

func DoublePointer(x *int) {
	*x = *x * 2
}

func CreateOnStack() int {
	x := 42
	return x
}

func CreateOnHeap() *int {
	x := 42
	return &x
}

func SwapValues(a, b int) (int, int) {
	return b, a
}

func SwapPointers(a, b *int) {
	temp := *a
	*a = *b
	*b = temp
}
