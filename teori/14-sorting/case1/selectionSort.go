package main

import "fmt"

const NMAX = 100

type tabInt [NMAX]int

// Procedure mengurutkan(in/out A : tabInt, in N : integer)
// I.S. terdefinisi array A yang berisi N bilangan bulat
// F.S. array A terurut secara DESCENDING dengan menggunakan algoritma Selection Sort
func mengurutkan(A *tabInt, N int) {
	var pass, idx, i, temp int

	pass = 1
	for pass <= N-1 {
		idx = pass - 1
		i = pass
		for i < N {
			if A[idx] < A[i] {
				idx = i
			}
			i = i + 1
		}
		temp = A[pass-1]
		A[pass-1] = A[idx]
		A[idx] = temp
		pass = pass + 1
	}
}

// Procedure untuk menampilkan isi array
func tampilArray(A tabInt, N int) {
	for i := 0; i < N; i++ {
		fmt.Printf("%d ", A[i])
	}
	fmt.Println()
}

func main() {
	var A tabInt
	var N int

	fmt.Print("Masukkan jumlah elemen (N): ")
	fmt.Scan(&N)

	fmt.Println("Masukkan elemen array:")
	for i := 0; i < N; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Print("Array sebelum diurutkan: ")
	tampilArray(A, N)

	mengurutkan(&A, N)

	fmt.Print("Array setelah diurutkan (Descending): ")
	tampilArray(A, N)
}
