package main

import "testing"

func Test_code(t *testing.T) {
	out := code(3, []int{1, 2, 3}, []int{1, 2, 3})
	expected := 2

	if out != expected {
		t.Errorf("got %d, wanted %d", out, expected)
	}
}

func Test_printFibonacci(t *testing.T) {
	out := printFibonacci(5)
	expected := 12

	if out != expected {
		t.Errorf("got %d, wanted %d", out, expected)
	}
}