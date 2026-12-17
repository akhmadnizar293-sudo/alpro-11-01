# <h1 align="center">Tugas Pendahuluan Modul 13 - Find Min Max</h1>

<p align="center">Laporan Tugas Pendahuluan - 109092600018</p>

## Modul 13 - FIND MIN MAX

### 1. digitpuluhan.go

```go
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

```

##### Output

![Screenshot Output Unguided](tp/digitpuluhan/output.png)

#### Deskripsi

Program mencari bilangan dengan digit puluhan terbesar dan terkecil dari sekumpulan bilangan. Fungsi `puluhan` mengambil digit kedua dari kanan dengan `(x / 10) % 10`. Jika digit puluhannya sama, `idxPuluhanMax` memilih bilangan yang lebih besar dan `idxPuluhanMin` memilih bilangan yang lebih kecil.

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

func idxTerbaik(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai || (T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func idxTerendah(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai || (T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func diAtasRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}

	rata := float64(total) / float64(n)
	jumlah := 0
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rata {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	var T TabPeserta
	var n int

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

	terbaik := T[idxTerbaik(T, n)]
	terendah := T[idxTerendah(T, n)]
	jumlahDiAtas := diAtasRata(T, n)

	fmt.Println("Peserta terbaik:")
	fmt.Printf("%s %s %d %d\n", terbaik.id, terbaik.nama, terbaik.nilai, terbaik.durasi)
	fmt.Println("Peserta dengan nilai terendah:")
	fmt.Printf("%s %s %d %d\n", terendah.id, terendah.nama, terendah.nilai, terendah.durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:")
	fmt.Println(jumlahDiAtas)
}

```

##### Output

![Screenshot Output Unguided](tp/lomba/output.png)

#### Deskripsi

Program mencari peserta lomba terbaik, peserta dengan nilai terendah, dan jumlah peserta dengan nilai di atas rata-rata tanpa mengurutkan data. Jika nilainya sama, peserta terbaik dipilih dari durasi tercepat dan peserta terendah dipilih dari durasi terlama. Fungsi `diAtasRata` menghitung rata-rata nilai lalu menghitung peserta yang nilainya melebihi rata-rata tersebut.

## Kesimpulan

Pencarian nilai ekstrim dilakukan dengan menyimpan indeks elemen terbaik sambil menelusuri array, dan kriteria tambahan dipakai ketika nilai utamanya sama. `struct` mengelompokkan data peserta dalam satu tipe sehingga bisa disimpan dalam array.
