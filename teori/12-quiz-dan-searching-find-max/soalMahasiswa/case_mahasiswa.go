package main

import "fmt"

const NMAX int = 1000

type wisudawan struct {
	nama     string
	nim      string
	eprt     int
	semester int
	ipk      float64
}

type tabWisudawan [NMAX]wisudawan

// 1. Procedure untuk pengisian array wisudawan
func isiArray(T *tabWisudawan, n *int) {
	var nama, nim string
	*n = 0

	fmt.Scan(&nama, &nim)
	for nim != "none" && *n < NMAX {
		T[*n].nama = nama
		T[*n].nim = nim
		fmt.Scan(&T[*n].eprt, &T[*n].semester, &T[*n].ipk)
		*n++
		fmt.Scan(&nama, &nim)
	}
}

// 2a. Function untuk mencari EPrT tertinggi
func eprtTertinggi(T tabWisudawan, n int) int {
	if n == 0 {
		return 0
	}
	max := T[0].eprt
	for i := 1; i < n; i++ {
		if T[i].eprt > max {
			max = T[i].eprt
		}
	}
	return max
}

// 2b. Function untuk mencari IPK terendah
func ipkTerendah(T tabWisudawan, n int) float64 {
	if n == 0 {
		return 0
	}
	min := T[0].ipk
	for i := 1; i < n; i++ {
		if T[i].ipk < min {
			min = T[i].ipk
		}
	}
	return min
}

// 2c. Function untuk mencari rata-rata semester lulusan
func rataRataSemester(T tabWisudawan, n int) float64 {
	if n == 0 {
		return 0
	}
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].semester
	}
	return float64(total) / float64(n)
}

// 3. Program utama
func main() {
	var data tabWisudawan
	var n int

	isiArray(&data, &n)

	fmt.Printf("EPrT Tertinggi: %d\n", eprtTertinggi(data, n))
	fmt.Printf("IPK Terendah: %.2f\n", ipkTerendah(data, n))
	fmt.Printf("Rata-rata Semester: %.2f\n", rataRataSemester(data, n))
}
