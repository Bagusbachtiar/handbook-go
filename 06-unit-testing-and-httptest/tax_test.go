package tax

import "testing"

func TestCalculateNetSalary(t *testing.T) {
	// 1. Table of test cases (a slice of anonymous structs)
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{name: "Low salary tax-free", input: 30, expected: 30},
		{name: "Boundary at 60 taxed", input: 60, expected: 57},
		{name: "High salary 100 taxed", input: 100, expected: 95},
	}

	// 2. Loop through every test case
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateNetSalary(tc.input)
			if got != tc.expected {
				t.Errorf("CalculateNetSalary(%d) = %d; want %d", tc.input, got, tc.expected)
			}
		})
	}
}
