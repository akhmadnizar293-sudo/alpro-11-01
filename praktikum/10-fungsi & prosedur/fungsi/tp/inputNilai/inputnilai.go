package main

import "fmt"

const NMAX = 100

type student struct {
	nim   string
	name  string
	grade float64
}

type students [NMAX]student

func cariNIM(T students, n int, nim string) int {
	for i := 0; i < n; i++ {
		if T[i].nim == nim {
			return i
		}
	}
	return -1
}

func rataRata(T students, n int) float64 {
	total := 0.0
	for i := 0; i < n; i++ {
		total += T[i].grade
	}
	return total / float64(n)
}

func main() {
	var data students
	var n int
	var nim, name string
	var grade float64

	fmt.Scan(&nim)
	for nim != "STOP" {
		fmt.Scan(&name, &grade)
		if cariNIM(data, n, nim) == -1 && n < NMAX {
			data[n].nim = nim
			data[n].name = name
			data[n].grade = grade
			n++
		}
		fmt.Scan(&nim)
	}

	for i := 0; i < n; i++ {
		fmt.Println(data[i].nim, data[i].name, data[i].grade)
	}

	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(data, n))
}
