package main

import "fmt"

func add(a, b int) int { //fungsi punya keyword type data pengembalian dan return
	return a + b
}

func eating() { //procedur punya keyword void dan tidak punya return
	fmt.Println("saya lapar")
	fmt.Println("saya ambil piring")
	fmt.Println("saya ambil nasi dan beberapa lauk")
	fmt.Println("saya makan nasi dan lauk")
}

func hitungF(x, y int) { //ini procedur
	var hasil int
	hasil = 2*x + y - 5
	fmt.Println(hasil)
}

func hitungFF(x, y int) int { //ini function
	var hasil int
	hasil = 2*x + y - 5
	return hasil
}

func main() {
	var jeip int
	fmt.Scan(&jeip)

	fmt.Println(add(3, 4))      //cara panggil fungsi
	eating()                    //cara panggil prosedur
	fmt.Println(hitungFF(3, 4)) //ini panggil fungsi
	hitungF(2, 3)               //cara panggil prosedur
	x := 5
	y := 10
	hitungF(x, y)  //bisa juga pake variable
	hitungF(x, 8) //bisa juga pake campuran variable dan nilai
	hitungF(x, jeip) //bisa juga pake nilai variable yang diinput user
}
