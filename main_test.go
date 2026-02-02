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
		// Requirement: At least 6 cases including 2, small primes, composites, edge cases
		{"check 2 (smallest prime)", 2, true, false},      // Smallest prime
		{"check 3 (small prime)", 3, true, false},         // Small prime
		{"check 4 (small composite)", 4, false, false},    // Small composite
		{"check 17 (larger prime)", 17, true, false},      // Larger prime
		{"check 20 (larger composite)", 20, false, false}, // Larger composite
		{"check 1 (edge case < 2)", 1, false, true},       // Error: < 2
		{"check 0 (edge case < 2)", 0, false, true},       // Error: < 2
		{"check negative (edge case)", -5, false, true},   // Error: < 2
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
		// Requirement: At least 5 cases including base^0, 0^n, negative exponents
		{"2 power 3", 2, 3, 8, false},                 // Standard case
		{"base power 0", 10, 0, 1, false},             // Edge case: x^0 = 1
		{"0 power n", 0, 5, 0, false},                 // Edge case: 0^n = 0
		{"negative exponent", 2, -2, 0, true},         // Error case: negative exponent
		{"negative base odd power", -2, 3, -8, false}, // Negative base handling
		{"negative base even power", -2, 2, 4, false}, // Negative base handling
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
