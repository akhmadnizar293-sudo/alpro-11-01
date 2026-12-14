package main

import "fmt"

func jumlahKuadrat(n int) int {
	var hasil int

	for i := 1; i <= n; i++ {
		hasil = hasil + (i * i)
	}

	return hasil
}

func main() {
	var n int

	fmt.Scan(&n)
	hasil := jumlahKuadrat(n)

	fmt.Println(hasil)
}
