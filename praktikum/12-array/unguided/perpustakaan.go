package main

import "fmt"

const NMAX = 100

type book struct {
	code, title     string
	borrowed, pages int
}

type books [NMAX]book

func bacaData(T *books, n *int) {
	var code string
	*n = 0
	fmt.Scan(&code)
	for code != "SELESAI" && *n < NMAX {
		T[*n].code = code
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n++
		fmt.Scan(&code)
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	i := 0
	for i < *n {
		if T[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n--
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T books, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idx].borrowed || (T[i].borrowed == T[idx].borrowed && T[i].pages < T[idx].pages) {
			idx = i
		}
	}
	return idx
}

func main() {
	var data books
	var n, x int

	bacaData(&data, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(data, n)

	hapusBuku(&data, &n, x)

	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
	} else {
		cetakData(data, n)
		fmt.Printf("Total peminjaman: %d\n", totalPinjam(data, n))
		fav := idxFavorit(data, n)
		fmt.Println("Buku paling sering dipinjam:")
		fmt.Println(data[fav].code, data[fav].title, data[fav].borrowed, data[fav].pages)
	}
}
