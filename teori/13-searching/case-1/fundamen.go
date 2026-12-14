package main

import "fmt"

const nMax = 1000

type TabInt [nMax]int

func main() {
	data := TabInt{18, 7, 25, 7, 12, 12, 31}
	n := 6
	aktif := data[:n]
	fmt.Println("Jumlah Data pada variable aktif adalah:", len(aktif))

	fmt.Println("Masukkan data yang dicari: ", aktif)
}
