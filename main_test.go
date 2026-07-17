package main

import (
	"fmt"
	"strings"
	"testing"
)

type TestSumItem struct {
	input    []int
	expected int
}

func TestSum(t *testing.T) {
	var tests = map[string]TestSumItem{
		"Test 1": {input: []int{1, 4}, expected: 5},
		"Test 2": {input: []int{1, 2, 3, 4}, expected: 10},
		"Test 3": {input: []int{1, 2}, expected: 3},
		"Test 4": {input: []int{-1, 2}, expected: 1},
	}

	var result int
	for testName, test := range tests {
		t.Run(testName, func(t *testing.T) {
			result = sum(test.input...)
			if result != test.expected {
				t.Errorf("testSum(%v) = %d; want %d", joinWithCommas(test.input), result, test.expected)
			}
		})
	}
}

func BenchmarkSum(b *testing.B) {
	for b.Loop() {
		sum(1, 4)
	}
}

func joinWithCommas[T any](slice []T) string {
	return strings.Trim(strings.Join(strings.Fields(fmt.Sprint(slice)), ", "), "[]")
}
