package main

import "fmt"

func main() {
	var jenis string
	var lama, tarif int

	fmt.Scan(&jenis)
	fmt.Scan(&lama)

	if jenis == "Mobil" {
		if lama <= 1 {
			tarif = 5000
		} else {
			tarif = 5000 + (lama-1)*3000
		}
		if lama > 24 {
			tarif += 50000
		}
	} else if jenis == "Motor" {
		if lama <= 1 {
			tarif = 3000
		} else {
			tarif = 3000 + (lama-1)*2000
		}
		if lama > 24 {
			tarif += 30000
		}
	}

	fmt.Println(tarif)
}
