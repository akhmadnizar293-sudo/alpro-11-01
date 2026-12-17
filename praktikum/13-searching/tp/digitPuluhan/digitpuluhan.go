package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0
	pMax := puluhan(A[0])
	for i := 1; i < n; i++ {
		p := puluhan(A[i])
		if p > pMax || (p == pMax && A[i] > A[idx]) {
			idx = i
			pMax = p
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0
	pMin := puluhan(A[0])
	for i := 1; i < n; i++ {
		p := puluhan(A[i])
		if p < pMin || (p == pMin && A[i] < A[idx]) {
			idx = i
			pMin = p
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)
	if n <= 0 {
		return
	}
	if n > 100 {
		n = 100
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Printf("Digit puluhan terbesar: %d\n", A[idxPuluhanMax(A, n)])
	fmt.Printf("Digit puluhan terkecil: %d\n", A[idxPuluhanMin(A, n)])
}
