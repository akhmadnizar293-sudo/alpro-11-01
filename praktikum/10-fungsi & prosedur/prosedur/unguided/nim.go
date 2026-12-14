package main

import "fmt"

const NMAX = 2002

type tabNIM [NMAX]int

func cariNIM(T tabNIM, n int, x int, idx *int) {
	*idx = -1
	i := 0
	for i < n && *idx == -1 {
		if T[i] == x {
			*idx = i
		}
		i++
	}
}

func ubahNIM(T *tabNIM, idx int, baru int) {
	T[idx] = baru
}

func cetak(T tabNIM, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i])
	}
}

func main() {
	var data tabNIM
	var n, cari, baru, indeks int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i])
	}

	fmt.Scan(&cari)
	cariNIM(data, n, cari, &indeks)

	if indeks != -1 {
		fmt.Scan(&baru)
		ubahNIM(&data, indeks, baru)
		fmt.Printf("Mahasiswa dengan NIM %d terdaftar pada posisi ke-%d\n", cari, indeks+1)
		fmt.Println("Daftar NIM setelah terjadi perubahan data:")
		cetak(data, n)
	} else {
		fmt.Println("NIM tidak ditemukan dalam sistem")
	}
}
