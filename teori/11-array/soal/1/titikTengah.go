package main

import "fmt"

type titik struct {
	x, y float64
}

func tengah(P1, P2 titik) titik {
	var hasil titik
	hasil.x = (P1.x + P2.x) / 2
	hasil.y = (P1.y + P2.y) / 2
	return hasil
}

func main() {
	var P1, P2, P3 titik
	fmt.Scan(&P1.x, &P1.y, &P2.x, &P2.y)
	P3 = tengah(P1, P2)
	fmt.Println(P3.x, P3.y)
}
