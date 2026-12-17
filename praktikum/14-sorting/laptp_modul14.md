# <h1 align="center">Tugas Pendahuluan Modul 14 - Searching dan Sorting</h1>

<p align="center">Laporan Tugas Pendahuluan - 109092600018</p>

## Modul 14 - SEARCHING DAN SORTING

### 1. digitpuluhan.go

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		temp := A[i]
		pTemp := puluhan(temp)
		j := i - 1
		for j >= 0 && (puluhan(A[j]) > pTemp || (puluhan(A[j]) == pTemp && A[j] > temp)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	ada := false
	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ada {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ada = true
		}
	}
	if !ada {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d int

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
	fmt.Scan(&d)

	insertionSortPuluhan(&A, n)

	fmt.Print("Data setelah sorting:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()

	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
	cariPuluhan(A, n, d)
}

```

##### Output

![Screenshot Output Unguided](tp/digitPuluhan/output.png)

#### Deskripsi

Program mengurutkan bilangan berdasarkan digit puluhannya dengan Insertion Sort, dan jika digit puluhannya sama, bilangan yang lebih kecil didahulukan. Fungsi `puluhan` mengambil digit kedua dari kanan dengan `(x / 10) % 10`. Setelah terurut, `cariPuluhan` menampilkan semua bilangan dengan digit puluhan `d`, atau "tidak ada" jika tidak ditemukan.

### 2. lomba.go

```go
package main

import "fmt"

const NMAX int = 100

type Peserta struct {
	id, nama      string
	nilai, durasi int
}

type TabPeserta [NMAX]Peserta

func selectionSortPeserta(T *TabPeserta, n int) {
	for i := 0; i < n-1; i++ {
		idxBest := i
		for j := i + 1; j < n; j++ {
			if T[j].nilai > T[idxBest].nilai || (T[j].nilai == T[idxBest].nilai && T[j].durasi < T[idxBest].durasi) {
				idxBest = j
			}
		}
		if idxBest != i {
			T[i], T[idxBest] = T[idxBest], T[i]
		}
	}
}

func cariID(T TabPeserta, n int, id string) int {
	for i := 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var T TabPeserta
	var n int
	var targetID string

	fmt.Scan(&n)
	if n <= 0 {
		return
	}
	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Scan(&targetID)

	selectionSortPeserta(&T, n)

	fmt.Println("Data setelah diurutkan:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	idx := cariID(T, n, targetID)
	if idx == -1 {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", targetID)
	} else {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", T[idx].id, T[idx].nama, idx+1)
	}
}

```

##### Output

![Screenshot Output Unguided](tp/lomba/output.png)

#### Deskripsi

Program mengurutkan peserta lomba dengan Selection Sort dari nilai tertinggi, dan jika nilainya sama, peserta dengan durasi tercepat didahulukan. Setelah data ditampilkan, `cariID` mencari peserta berdasarkan ID, lalu program menampilkan peringkatnya (indeks + 1) atau pesan tidak ditemukan.

## Kesimpulan

Insertion Sort dan Selection Sort mengurutkan data berdasarkan kriteria tertentu, dan kriteria tambahan dipakai ketika nilai utamanya sama. `struct` mengelompokkan data peserta dalam satu tipe sehingga bisa disimpan dalam array dan dicari berdasarkan salah satu atributnya.
