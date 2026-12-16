package main

import "fmt"

func main() {
	var n, lebar, sempit int

	fmt.Scan(&n)
	for i := 1; i <= n; i++ {
		fmt.Scan(&lebar)
		if i == 1 || lebar < sempit {
			sempit = lebar
		}
	}

	fmt.Println(sempit)
}
