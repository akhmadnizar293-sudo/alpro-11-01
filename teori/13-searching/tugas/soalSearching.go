package main

import "fmt"

const NMAX = 100

type Monster struct {
	nama    string
	hp      int
	attack  int
	defense int
	speed   int
}

type TabMonster [NMAX]Monster

func prosesMonster(data TabMonster, n int, x string) (string, string, string) {
	idxMax := 0
	idxMin := 0

	for i := 1; i < n; i++ {
		if data[i].hp > data[idxMax].hp {
			idxMax = i
		}
		if data[i].hp < data[idxMin].hp {
			idxMin = i
		}
	}

	namaMax := data[idxMax].nama
	namaMin := data[idxMin].nama

	hasilCari := "Monster tidak ditemukan"
	i := 0
	ditemukan := false

	for i < n && !ditemukan {
		if data[i].nama == x {
			hasilCari = fmt.Sprintf("%s %d %d %d %d",
				data[i].nama, data[i].hp, data[i].attack, data[i].defense, data[i].speed)
			ditemukan = true
		}
		i++
	}

	return namaMax, namaMin, hasilCari
}

func main() {
	var arena TabMonster
	var n int
	var cariNama string

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&arena[i].nama, &arena[i].hp, &arena[i].attack, &arena[i].defense, &arena[i].speed)
	}

	fmt.Scan(&cariNama)

	maxHP, minHP, infoMonster := prosesMonster(arena, n, cariNama)

	fmt.Println(maxHP)
	fmt.Println(minHP)
	fmt.Println(infoMonster)
}
