package main

import "fmt"

const NMAX int = 100

type mahasiswa struct {
	nim, nama, prodi string
}

type arrMahasiswa [NMAX]mahasiswa

func inputData(A *arrMahasiswa, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].nim, &A[i].nama, &A[i].prodi)
	}
}

func cariData(A arrMahasiswa, n int, nim string) int {
	for i := 0; i < n; i++ {
		if A[i].nim == nim {
			return i
		}
	}
	return -1
}

func hapusData(A *arrMahasiswa, n *int, idx int) {
	for i := idx; i < *n-1; i++ {
		A[i] = A[i+1]
	}
	*n--
}

func cetakData(A arrMahasiswa, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %s\n", A[i].nim, A[i].nama, A[i].prodi)
	}
}

func main() {
	var A arrMahasiswa
	var n int
	var targetNIM string

	fmt.Scan(&n)
	if n > NMAX {
		n = NMAX
	}

	inputData(&A, n)
	fmt.Scan(&targetNIM)

	idx := cariData(A, n, targetNIM)
	fmt.Printf("Index: %d\n", idx)

	if idx == -1 {
		fmt.Println("Tidak ada data yang dihapus")
	} else {
		hapusData(&A, &n, idx)
	}

	cetakData(A, n)
}
