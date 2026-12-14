package main

import "fmt"

const NMAX = 100

type tabInt [NMAX]int

func sequentialSearch(T tabInt, n int, x int) bool {
	ketemu := false
	i := 0
	for i < n && !ketemu {
		if T[i] == x {
			ketemu = true
		}
		i++
	}
	return ketemu
}

func irisanHimpunan(A tabInt, nA int, B tabInt, nB int, C *tabInt, nC *int) {
	*nC = 0
	for i := 0; i < nA; i++ {
		if sequentialSearch(B, nB, A[i]) {
			C[*nC] = A[i]
			*nC++
		}
	}
}

func cetakHimpunan(T tabInt, n int) {
	fmt.Print("[")
	for i := 0; i < n; i++ {
		fmt.Print(T[i])
		if i < n-1 {
			fmt.Print(", ")
		}
	}
	fmt.Println("]")
}

func main() {
	A := tabInt{11, 28, 33, 64}
	nA := 4

	B := tabInt{3, 11, 7, 28}
	nB := 4

	var hasil tabInt
	var nHasil int

	irisanHimpunan(A, nA, B, nB, &hasil, &nHasil)
	cetakHimpunan(hasil, nHasil)

	C := tabInt{1, 2, 3}
	nC := 3

	D := tabInt{4, 5, 6}
	nD := 3

	irisanHimpunan(C, nC, D, nD, &hasil, &nHasil)
	cetakHimpunan(hasil, nHasil)
}
