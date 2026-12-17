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
