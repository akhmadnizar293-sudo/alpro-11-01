package main

import "fmt"

const NMAX = 999

type player struct {
	nickname string
	score    int
}

type tabPlayer [NMAX]player

func rataRata(T tabPlayer, n int) float64 {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].score
	}
	return float64(total) / float64(n)
}

func idxTertinggi(T tabPlayer, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		if T[i].score > T[idxMax].score {
			idxMax = i
		}
	}
	return idxMax
}

func hitungDiAtas(T tabPlayer, n int, batas float64) int {
	jumlah := 0
	for i := 0; i < n; i++ {
		if float64(T[i].score) > batas {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	var data tabPlayer
	var n int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].nickname, &data[i].score)
	}

	avg := rataRata(data, n)
	idxMax := idxTertinggi(data, n)
	diAtas := hitungDiAtas(data, n, avg)

	fmt.Printf("Rata-rata skor: %.2f\n", avg)
	fmt.Printf("Player terbaik: %s (%d)\n", data[idxMax].nickname, data[idxMax].score)
	fmt.Printf("Jumlah player di atas rata-rata: %d\n", diAtas)
}
