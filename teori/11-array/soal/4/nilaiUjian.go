package main

import "fmt"

const NMAX int = 100

type tabNilai [NMAX]int

func inputData(t *tabNilai, n *int) {
	var nilai int
	*n = 0

	fmt.Scan(&nilai)
	for nilai >= 0 && *n < NMAX {
		t[*n] = nilai
		*n++
		fmt.Scan(&nilai)
	}
}

func tertinggi(t tabNilai, n int) int {
	if n == 0 {
		return 0
	}

	max := t[0]
	for i := 1; i < n; i++ {
		if t[i] > max {
			max = t[i]
		}
	}
	return max
}

func main() {
	var nilaiA, nilaiB tabNilai
	var nA, nB int

	inputData(&nilaiA, &nA)
	inputData(&nilaiB, &nB)

	fmt.Println(tertinggi(nilaiA, nA))
	fmt.Println(tertinggi(nilaiB, nB))
}
