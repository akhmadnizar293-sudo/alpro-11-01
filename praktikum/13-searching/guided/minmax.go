package main

import "fmt"

const MAX int = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)
	if n <= 0 {
		return
	}
	if n > MAX {
		n = MAX
	}

	inputData(&A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	var adaKecil2, adaBesar2 bool
	var nilaiKecil2, nilaiBesar2 int

	keduaTerkecil(A, n, minVal, &adaKecil2, &nilaiKecil2)
	keduaTerbesar(A, n, maxVal, &adaBesar2, &nilaiBesar2)

	fmt.Println("Data:")
	printData(A, n)
	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	if adaKecil2 {
		fmt.Printf("Terkecil kedua: %d\n", nilaiKecil2)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	if adaBesar2 {
		fmt.Printf("Terbesar kedua: %d\n", nilaiBesar2)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}
