package main

import "fmt"

func konversiBerat(kg float64) (gram, ons, pon float64) {
	gram = kg * 1000
	ons = gram / 100
	pon = gram / 500

	return
}

func main() {
	var kg float64
	fmt.Scan(&kg)

	gram, ons, pon := konversiBerat(kg)

	fmt.Println(gram, "gram")
	fmt.Println(ons, "ons")
	fmt.Println(pon, "pon")
}
