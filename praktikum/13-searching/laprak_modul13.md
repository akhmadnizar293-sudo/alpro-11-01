# <h1 align="center">Laporan Praktikum Modul 13 - Find Min Max</h1>

<p align="center">Akhmad Nizar - 109092600018</p>

## Dasar Teori

### A. Nilai Ekstrim

Nilai ekstrim (terkecil atau terbesar) dicari dengan menelusuri array sekali jalan. Penampung diisi elemen pertama, lalu diperbarui setiap ada elemen yang lebih kecil atau lebih besar. Yang disimpan adalah indeksnya, sehingga posisi dan seluruh data elemen tetap bisa diakses.

### B. Nilai Sama dan Elemen Bersyarat

Dengan `<` atau `>` murni, indeks yang pertama muncul dipertahankan saat ada nilai sama. Kriteria tambahan ditulis pada kondisi perbandingan. Jika hanya elemen tertentu yang dihitung, indeks diawali `-1` sebagai penanda belum ada elemen yang memenuhi syarat.

### C. Nilai Kedua

Nilai terkecil kedua adalah nilai terkecil yang lebih besar dari minimum (terbesar kedua adalah yang lebih kecil dari maksimum), dicari tanpa mengurutkan array. Penanda boolean menunjukkan apakah nilai tersebut ada.

## Guided

### 1. minmax.go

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

```

#### Deskripsi

Program mencari nilai terkecil dan terbesar beserta indeksnya, lalu nilai terkecil kedua dan terbesar kedua tanpa mengurutkan array. Nilai kedua dikirim lewat pointer bersama penanda `ada`, dan jika semua elemen sama ditampilkan "tidak ada".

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

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 != 0 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)
	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	ganjilIdx := idxGanjilMin(T, n)
	if ganjilIdx == -1 {
		fmt.Println("Tidak ada penonton kursi ganjil")
	} else {
		cetakPenonton(T[ganjilIdx])
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	genapIdx := idxGenapMax(T, n)
	if genapIdx == -1 {
		fmt.Println("Tidak ada penonton kursi genap")
	} else {
		cetakPenonton(T[genapIdx])
	}
}

```

##### Output

![Screenshot Output Unguided](unguided/output.png)

#### Deskripsi

Program mencari penonton kursi ganjil dengan nomor terkecil dan kursi genap dengan nomor terbesar. Indeks diawali `-1` sebagai penanda belum ada penonton, sehingga pesan "Tidak ada penonton" dapat ditampilkan.

## Kesimpulan

Nilai ekstrim dicari dengan menelusuri array sambil menyimpan indeks elemen terbaik. Kondisi tambahan menangani nilai sama dan elemen bersyarat, sedangkan `-1` atau boolean menandai hasil yang tidak ada. Nilai kedua juga dapat dicari tanpa mengurutkan data.

## Referensi

1. The Go Authors. (2024). _The Go Programming Language Specification_. https://go.dev/ref/spec
2. Donovan, A. A., & Kernighan, B. W. (2015). _The Go Programming Language_. New York: Addison-Wesley
3. Laboratorium Praktikum Informatika. (2026). _Modul 13: Find Min Max - Algoritma dan Pemrograman 2_. Bandung: Fakultas Informatika, Universitas Telkom
