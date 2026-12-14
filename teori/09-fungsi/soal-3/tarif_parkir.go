package main

import "fmt"

func hitungParkir(jam int) int {
	var tarif int

	if jam <= 2 {
		tarif = 5000
	} else {
		tarif = 5000 + (jam-2)*3000
	}

	return tarif
}

func main() {
	var jam int

	fmt.Scan(&jam)
	hasil := hitungParkir(jam)

	fmt.Println(hasil)
}
