package main

import "fmt"

func cekSama(hasil *bool, a *int, b int) {
	*a = 11
	b = 11
	*hasil = *a == b
	fmt.Println(*hasil)
}

func main() {
	var a, b int
	var hasil bool
	a = 10
	b = 10
	hasil = false
	cekSama(&hasil, &a, b)
	fmt.Println(a)
	fmt.Println(b) //prosedur dengan pass by reference untuk hasil dan pass by value untuk a dan b
	fmt.Println(hasil)
}
