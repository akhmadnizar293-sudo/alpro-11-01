package main

import "fmt"

const NMAX int = 100

type Pembalap struct {
	nama     string
	waktuLap float64
	topSpeed int
	pitStop  int
	poin     int
}

type TabPembalap [NMAX]Pembalap

func cariDataEkstrim(data TabPembalap, n int) (string, string, Pembalap) {
	idxMaxSpeed := 0
	idxMinSpeed := 0
	idxMinLap := 0

	for i := 1; i < n; i++ {
		if data[i].topSpeed > data[idxMaxSpeed].topSpeed {
			idxMaxSpeed = i
		}
		if data[i].topSpeed < data[idxMinSpeed].topSpeed {
			idxMinSpeed = i
		}
		if data[i].waktuLap < data[idxMinLap].waktuLap {
			idxMinLap = i
		}
	}

	return data[idxMaxSpeed].nama, data[idxMinSpeed].nama, data[idxMinLap]
}

func main() {
	var data TabPembalap
	var n int

	fmt.Scan(&n)

	if n <= 0 {
		fmt.Println("Data kosong")
		return
	}

	if n > NMAX {
		n = NMAX
	}

	for i := 0; i < n; i++ {
		fmt.Scan(
			&data[i].nama,
			&data[i].waktuLap,
			&data[i].topSpeed,
			&data[i].pitStop,
			&data[i].poin,
		)
	}

	namaMaxSpeed, namaMinSpeed, tercepat := cariDataEkstrim(data, n)

	fmt.Println(namaMaxSpeed)
	fmt.Println(namaMinSpeed)
	fmt.Printf("%s %.2f %d %d %d\n",
		tercepat.nama,
		tercepat.waktuLap,
		tercepat.topSpeed,
		tercepat.pitStop,
		tercepat.poin,
	)
}
