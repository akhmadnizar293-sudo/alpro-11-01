# <h1 align="center">Laporan Praktikum Modul 14 - Searching dan Sorting</h1>

<p align="center">Akhmad Nizar - 109092600018</p>

## Dasar Teori

### A. Insertion Sort

Insertion Sort mengurutkan array dengan mengambil satu elemen dari bagian yang belum terurut, lalu menyisipkannya ke posisi yang tepat pada bagian yang sudah terurut.

### B. Selection Sort

Selection Sort mengurutkan array dengan mencari elemen terkecil pada bagian yang belum terurut, lalu menukarnya ke posisi paling depan bagian tersebut.

### C. Binary Search

Binary Search mencari data pada array yang sudah terurut dengan membagi ruang pencarian menjadi dua secara berulang sampai data ditemukan atau `kiri > kanan`.

### D. Tipe Bentukan dan Array

Tipe bentukan (`struct`) menggabungkan beberapa atribut dalam satu data, dan array dari tipe bentukan menyimpan sejumlah data tersebut. Pengurutan dan pencarian dapat dilakukan berdasarkan salah satu atributnya. Parameter keluaran dilewatkan dengan pointer.

## Guided

### 1. urutcari.go

```go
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

func insertionSortAsc(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		temp := A[i]
		j := i - 1
		for j >= 0 && A[j] > temp {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func binarySearch(A arrInt, n, x int, langkah *int) int {
	kiri := 0
	kanan := n - 1
	*langkah = 0

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		*langkah++
		if A[tengah] == x {
			return tengah
		} else if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func main() {
	var A arrInt
	var n, q, x, langkah int

	fmt.Scan(&n)
	if n <= 0 {
		return
	}
	if n > MAX {
		n = MAX
	}

	inputData(&A, n)
	insertionSortAsc(&A, n)

	fmt.Print("Data terurut: ")
	printData(A, n)

	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&x)
		idx := binarySearch(A, n, x, &langkah)
		if idx != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", x, idx, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", x, langkah)
		}
	}
}

```

#### Deskripsi

Program mengurutkan n bilangan dengan Insertion Sort, lalu mencari tiap angka yang diminta dengan Binary Search dan menampilkan indeks beserta jumlah langkahnya, atau pesan tidak ditemukan.

## Unguided

### 1. penonton.go

```go
package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID, NomorKursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[idxMin].NomorKursi {
				idxMin = j
			}
		}
		if idxMin != i {
			T[i], T[idxMin] = T[idxMin], T[i]
		}
	}
}

func cariKursi(T arrPenonton, n, k int) int {
	kiri := 0
	kanan := n - 1

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if T[tengah].NomorKursi == k {
			return tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func main() {
	var T arrPenonton
	var n, q, k int

	fmt.Scan(&n)
	if n <= 0 {
		return
	}
	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	selectionSortKursi(&T, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", T[i].NomorKursi, T[i].Nama, T[i].ID)
	}

	fmt.Scan(&q)
	fmt.Println("=== HASIL PENCARIAN ===")
	for i := 0; i < q; i++ {
		fmt.Scan(&k)
		idx := cariKursi(T, n, k)
		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", k)
		}
	}
}

```

##### Output

![Screenshot Output Unguided](unguided/output.png)

#### Deskripsi

Program mengurutkan data penonton berdasarkan nomor kursi dengan Selection Sort, menampilkan daftarnya, lalu mencari tiap nomor kursi yang ditanyakan dengan Binary Search untuk menampilkan penonton yang menempati atau kursi kosong.

## Kesimpulan

Insertion Sort dan Selection Sort mengurutkan data, dan Binary Search mencari data pada array terurut dengan lebih cepat, termasuk pada array bertipe bentukan berdasarkan salah satu atributnya.

## Referensi

1. The Go Authors. (2024). _The Go Programming Language Specification_. https://go.dev/ref/spec
2. Donovan, A. A., & Kernighan, B. W. (2015). _The Go Programming Language_. New York: Addison-Wesley
3. Laboratorium Praktikum Informatika. (2026). _Modul 14: Searching dan Sorting - Algoritma dan Pemrograman 2_. Bandung: Fakultas Informatika, Universitas Telkom
