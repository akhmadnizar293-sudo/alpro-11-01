package main

import "fmt"

func urutTurun(a, b *int) {
	if *a < *b {
		temp := *a
		*a = *b
		*b = temp
	}
}

func main() {
	var x, y int

	for {
		fmt.Scan(&x, &y)

		if x == y {
			break
		}

		urutTurun(&x, &y)

		fmt.Println(x, y)
	}
}
