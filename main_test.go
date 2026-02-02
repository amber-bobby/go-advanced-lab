package main

import (
	"testing"
)

func TestFactorial(t *testing.T) {
	tests := []struct {
		name    string
		input   int
		want    int
		wantErr bool
	}{
		{"factorial of 0", 0, 1, false},
		{"factorial of 1", 1, 1, false},
		{"factorial of 5", 5, 120, false},
		{"factorial of 10", 10, 3628800, false},
		{"negative input", -1, 0, true},
		{"large negative", -100, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Factorial(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Factorial() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Factorial() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsPrime(t *testing.T) {
	tests := []struct {
		name    string
		input   int
		want    bool
		wantErr bool
	}{

		{"check 2 (smallest prime)", 2, true, false},
		{"check 3 (small prime)", 3, true, false},
		{"check 4 (small composite)", 4, false, false},
		{"check 17 (larger prime)", 17, true, false},
		{"check 20 (larger composite)", 20, false, false},
		{"check 1 (edge case < 2)", 1, false, true},
		{"check 0 (edge case < 2)", 0, false, true},
		{"check negative (edge case)", -5, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IsPrime(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("IsPrime() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("IsPrime() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPower(t *testing.T) {
	tests := []struct {
		name     string
		base     int
		exponent int
		want     int
		wantErr  bool
	}{

		{"2 power 3", 2, 3, 8, false},
		{"base power 0", 10, 0, 1, false},
		{"0 power n", 0, 5, 0, false},
		{"negative exponent", 2, -2, 0, true},
		{"negative base odd power", -2, 3, -8, false},
		{"negative base even power", -2, 2, 4, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Power(tt.base, tt.exponent)
			if (err != nil) != tt.wantErr {
				t.Errorf("Power() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Power() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMakeCounter(t *testing.T) {

	tests := []struct {
		name      string
		start     int
		steps     int
		wantStart int
	}{
		{"starts at 0", 0, 3, 1},
		{"starts at 10", 10, 3, 11},
		{"starts at negative", -5, 3, -4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			counter := MakeCounter(tt.start)

			for i := 1; i <= tt.steps; i++ {
				got := counter()
				want := tt.start + i
				if got != want {
					t.Errorf("call %d: got %d, want %d", i, got, want)
				}
			}
		})
	}

	t.Run("independence check", func(t *testing.T) {
		c1 := MakeCounter(0)
		c2 := MakeCounter(100)

		if got := c1(); got != 1 {
			t.Errorf("c1 first call: got %d, want 1", got)
		}
		if got := c2(); got != 101 {
			t.Errorf("c2 first call: got %d, want 101", got)
		}
		if got := c1(); got != 2 {
			t.Errorf("c1 second call: got %d, want 2", got)
		}

		if got := c2(); got != 102 {
			t.Errorf("c2 second call: got %d, want 102", got)
		}
	})
}

func TestMakeMultiplier(t *testing.T) {
	tests := []struct {
		name   string
		factor int
		input  int
		want   int
	}{
		{"double 5", 2, 5, 10},
		{"triple 5", 3, 5, 15},
		{"multiply by 0", 0, 100, 0},
		{"multiply by negative", -2, 5, -10},
		{"multiply negative by negative", -2, -5, 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			mult := MakeMultiplier(tt.factor)

			got := mult(tt.input)

			if got != tt.want {
				t.Errorf("MakeMultiplier(%d)(%d) = %d, want %d", tt.factor, tt.input, got, tt.want)
			}
		})
	}
}

func TestMakeAccumulator(t *testing.T) {
	tests := []struct {
		name    string
		initial int
		ops     func(func(int), func(int), func() int)
		want    int
	}{
		{
			name:    "simple addition",
			initial: 0,
			ops: func(add func(int), sub func(int), get func() int) {
				add(5)
				add(10)
			},
			want: 15,
		},
		{
			name:    "simple subtraction",
			initial: 10,
			ops: func(add func(int), sub func(int), get func() int) {
				sub(3)
				sub(2)
			},
			want: 5,
		},
		{
			name:    "mixed operations",
			initial: 100,
			ops: func(add func(int), sub func(int), get func() int) {
				add(50)
				sub(25)
				add(10)
			},
			want: 135,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			add, sub, get := MakeAccumulator(tt.initial)

			tt.ops(add, sub, get)

			got := get()
			if got != tt.want {
				t.Errorf("Final accumulator value = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestApply(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		op    func(int) int
		want  []int
	}{
		{
			"square numbers",
			[]int{1, 2, 3},
			func(x int) int { return x * x },
			[]int{1, 4, 9},
		},
		{
			"double numbers",
			[]int{2, 5, 0},
			func(x int) int { return x * 2 },
			[]int{4, 10, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Apply(tt.input, tt.op)
			// Helper to compare slices
			if len(got) != len(tt.want) {
				t.Errorf("Apply() len = %v, want %v", len(got), len(tt.want))
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("Apply()[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name      string
		input     []int
		predicate func(int) bool
		want      []int
	}{
		{
			"keep evens",
			[]int{1, 2, 3, 4, 5},
			func(x int) bool { return x%2 == 0 },
			[]int{2, 4},
		},
		{
			"keep greater than 10",
			[]int{5, 10, 15, 20},
			func(x int) bool { return x > 10 },
			[]int{15, 20},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Filter(tt.input, tt.predicate)
			if len(got) != len(tt.want) {
				t.Errorf("Filter() len = %v, want %v", len(got), len(tt.want))
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("Filter()[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestReduce(t *testing.T) {
	tests := []struct {
		name    string
		input   []int
		initial int
		op      func(int, int) int
		want    int
	}{
		{
			"sum",
			[]int{1, 2, 3, 4},
			0,
			func(acc, cur int) int { return acc + cur },
			10,
		},
		{
			"product",
			[]int{1, 2, 3, 4},
			1,
			func(acc, cur int) int { return acc * cur },
			24,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Reduce(tt.input, tt.initial, tt.op)
			if got != tt.want {
				t.Errorf("Reduce() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCompose(t *testing.T) {
	addTwo := func(x int) int { return x + 2 }
	double := func(x int) int { return x * 2 }

	tests := []struct {
		name string
		f    func(int) int
		g    func(int) int
		arg  int
		want int
	}{

		{"double then add", addTwo, double, 5, 12},

		{"add then double", double, addTwo, 5, 14},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			composed := Compose(tt.f, tt.g)
			got := composed(tt.arg)
			if got != tt.want {
				t.Errorf("Compose() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDoubling(t *testing.T) {
	t.Run("DoubleValue does not modify original", func(t *testing.T) {
		val := 10
		DoubleValue(val)
		if val != 10 {
			t.Errorf("DoubleValue modified the original! got %d, want 10", val)
		}
	})

	t.Run("DoublePointer modifies original", func(t *testing.T) {
		val := 10
		DoublePointer(&val)
		if val != 20 {
			t.Errorf("DoublePointer failed to modify original: got %d, want 20", val)
		}
	})
}

func TestSwapValues(t *testing.T) {
	x, y := 1, 2
	gotX, gotY := SwapValues(x, y)

	if gotX != 2 || gotY != 1 {
		t.Errorf("SwapValues() = (%d, %d); want (2, 1)", gotX, gotY)
	}
	if x != 1 || y != 2 {
		t.Errorf("SwapValues() modified original variables: x=%d, y=%d", x, y)
	}
}

func TestSwapPointers(t *testing.T) {
	x, y := 10, 20
	SwapPointers(&x, &y)

	if x != 20 || y != 10 {
		t.Errorf("SwapPointers() failed: x=%d, y=%d; want x=20, y=10", x, y)
	}
}

func TestHeapStackReturn(t *testing.T) {
	stackVal := CreateOnStack()
	if stackVal != 42 {
		t.Errorf("CreateOnStack() = %d; want 42", stackVal)
	}

	heapPtr := CreateOnHeap()
	if heapPtr == nil || *heapPtr != 42 {
		t.Errorf("CreateOnHeap() returned invalid pointer or value")
	}
}
