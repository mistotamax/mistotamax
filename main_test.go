package main

import "testing"

func TestAboveAverage(t *testing.T) {
	t.Log("Контрольний набір")
	analyze([]int{100, 100, 0, 500, 800})

	t.Log("Однакові значення")
	analyze([]int{100, 100, 100, 100, 100})
}
