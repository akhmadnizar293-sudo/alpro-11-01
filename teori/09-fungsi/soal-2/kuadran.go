package main

import "fmt"

func letak(x, y int) string {
	if x > 0 && y > 0 {
		return "Kuadran I"
	} else if x < 0 && y > 0 {
		return "Kuadran II"
	} else if x < 0 && y < 0 {
		return "Kuadran III"
	} else if x > 0 && y < 0 {
		return "Kuadran IV"
	} else if x == 0 && y == 0 {
		return "Titik Asal"
	} else if x == 0 {
		return "Sumbu Y"
	} else {
		return "Sumbu X"
	}
}

func main() {
	var x, y int

	fmt.Scan(&x, &y)
	hasil := letak(x, y)

	fmt.Println(hasil)
}
