package main

import "fmt"

func kemasDonat(total int) (p12, p6, p1 int) {
	p12 = total / 12
	sisa := total % 12

	p6 = sisa / 6
	sisa = sisa % 6

	p1 = sisa

	return
}

func main() {
	var total int

	fmt.Print("Masukkan total donat: ")
	fmt.Scan(&total)

	p12, p6, p1 := kemasDonat(total)

	fmt.Println(p12, "paket isi 12")
	fmt.Println(p6, "paket isi 6")
	fmt.Println(p1, "satuan")
}
