package main

import "fmt"

const NMAX int = 128

type tabInt [NMAX]int

func isiArray(T *tabInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}
}

func reverseArray(T *tabInt, n int) {
	for i := 0; i < n/2; i++ {
		T[i], T[n-1-i] = T[n-1-i], T[i]
	}
}

func isZigzag(T tabInt, n int) bool {
	if n <= 1 {
		return true
	}
	if n == 2 {
		return T[0] != T[1]
	}

	for i := 1; i < n-1; i++ {
		naikTurun := T[i] > T[i-1] && T[i] > T[i+1]
		turunNaik := T[i] < T[i-1] && T[i] < T[i+1]
		if !naikTurun && !turunNaik {
			return false
		}
	}
	return true
}

func cetakArray(T tabInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%d ", T[i])
	}
	fmt.Println()
}

func main() {
	var data tabInt
	var n int

	fmt.Print("Masukkan jumlah elemen (maksimal 128): ")
	fmt.Scan(&n)
	if n > NMAX {
		n = NMAX
	}

	fmt.Printf("Masukkan %d bilangan: ", n)
	isiArray(&data, n)

	fmt.Print("Isi array awal: ")
	cetakArray(data, n)
	fmt.Println("Apakah array awal zigzag?", isZigzag(data, n))

	reverseArray(&data, n)
	fmt.Print("Isi array setelah dibalik: ")
	cetakArray(data, n)
	fmt.Println("Apakah array setelah dibalik zigzag?", isZigzag(data, n))
}
