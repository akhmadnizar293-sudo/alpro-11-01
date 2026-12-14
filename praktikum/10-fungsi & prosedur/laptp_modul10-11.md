# <h1 align="center">Tugas Pendahuluan Modul 10 dan 11 - Fungsi dan Prosedur</h1>

<p align="center">Laporan Tugas Pendahuluan - 109092600018</p>

## Modul 10 - FUNGSI

### 1. raport.go

```go
package main

import "fmt"

const NMAX = 999

type rapot struct {
	matkul string
	nilai  int
}

type tabRapot [NMAX]rapot

func nilaiHuruf(x int) string {
	if x > 80 {
		return "A"
	} else if x > 70 {
		return "AB"
	} else if x > 65 {
		return "B"
	} else if x > 60 {
		return "BC"
	} else if x > 50 {
		return "C"
	} else if x > 40 {
		return "D"
	} else {
		return "E"
	}
}

func rataRata(T tabRapot, n int) float64 {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	return float64(total) / float64(n)
}

func main() {
	var data tabRapot
	var n int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].matkul, &data[i].nilai)
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %s\n", data[i].matkul, data[i].nilai, nilaiHuruf(data[i].nilai))
	}

	fmt.Printf("Rata-rata nilai: %.2f\n", rataRata(data, n))
}

```

##### Output

![Screenshot Output Unguided](fungsi/tp/raport/output.png)

#### Deskripsi

Program membaca mata kuliah beserta nilainya, lalu menampilkan nilai huruf tiap mata kuliah dan rata-ratanya. Fungsi `nilaiHuruf` mengubah angka menjadi huruf, sedangkan `rataRata` menghitung rata-rata seluruh nilai.

### 2. inputnilai.go

```go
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

```

##### Output

![Screenshot Output Unguided](fungsi/tp/inputnilai/output.png)

#### Deskripsi

Program membaca NIM, nama, dan nilai sampai NIM "STOP" dimasukkan. Fungsi `cariNIM` mengecek apakah NIM sudah ada, sehingga data ganda diabaikan. Setelah itu program menampilkan data unik dan rata-ratanya.

## Kesimpulan

Fungsi memecah program menjadi bagian kecil yang mengembalikan hasil lewat `return`, sehingga nilainya bisa langsung dipakai di tempat pemanggilan. `struct` mengelompokkan data yang saling berkaitan.

## Modul 11 - PROSEDUR

### 1. sekolah.go

```go
package main

import "fmt"

const NMAX = 1001

type tabMurid [NMAX]string

func cariMurid(T tabMurid, n int, nama string, posisi *int, ketemu *bool) {
	*ketemu = false
	i := 0
	for i < n && !(*ketemu) {
		if T[i] == nama {
			*ketemu = true
			*posisi = i + 1
		}
		i++
	}
}

func hitungHuruf(T tabMurid, n int, h byte, jumlah *int) {
	*jumlah = 0
	for i := 0; i < n; i++ {
		if len(T[i]) > 0 && T[i][0] == h {
			*jumlah++
		}
	}
}

func main() {
	var data tabMurid
	var n, posisi, jumlah int
	var cari string
	var ketemu bool

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i])
	}
	fmt.Scan(&cari)

	cariMurid(data, n, cari, &posisi, &ketemu)
	hitungHuruf(data, n, cari[0], &jumlah)

	if ketemu {
		fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n", posisi)
	} else {
		fmt.Println("Murid tidak terdaftar")
	}
	fmt.Printf("Jumlah murid dengan huruf awal %c: %d\n", cari[0], jumlah)
}

```

##### Output

![Screenshot Output Unguided](prosedur/tp/sekolah/output.png)

#### Deskripsi

Program menyimpan nama murid dalam array lalu mencari satu nama. Prosedur `cariMurid` mengirim nomor absen dan status ketemu lewat pointer, sedangkan `hitungHuruf` menghitung murid yang namanya berawalan huruf yang sama.

### 2. penduduk.go

```go
package main

import "fmt"

const NMAX = 1000

type penduduk struct {
	nama  string
	tahun int
	kota  string
}

type tabPenduduk [NMAX]penduduk

func cariTahun(T tabPenduduk, n, th int, idx *int) {
	*idx = -1
	i := 0
	for i < n && *idx == -1 {
		if T[i].tahun == th {
			*idx = i
		}
		i++
	}
}

func tertuaTermuda(T tabPenduduk, n int, tua, muda *penduduk) {
	*tua = T[0]
	*muda = T[0]
	for i := 1; i < n; i++ {
		if T[i].tahun < tua.tahun {
			*tua = T[i]
		}
		if T[i].tahun > muda.tahun {
			*muda = T[i]
		}
	}
}

func main() {
	var data tabPenduduk
	var n, th, idx int
	var tua, muda penduduk

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].tahun, &data[i].kota)
	}
	fmt.Scan(&th)

	cariTahun(data, n, th, &idx)
	tertuaTermuda(data, n, &tua, &muda)

	if idx != -1 {
		fmt.Printf("%s %d %s ditemukan di index ke-%d\n", data[idx].nama, data[idx].tahun, data[idx].kota, idx)
	} else {
		fmt.Println("Data tidak ditemukan")
	}
	fmt.Printf("Penduduk tertua: %s (%d)\n", tua.nama, tua.tahun)
	fmt.Printf("Penduduk termuda: %s (%d)\n", muda.nama, muda.tahun)
}

```

##### Output

![Screenshot Output Unguided](prosedur/tp/penduduk/output.png)

#### Deskripsi

Program menyimpan data penduduk (nama, tahun, kota) dalam array struct. Prosedur `cariTahun` mencari data dengan tahun tertentu, dan `tertuaTermuda` menentukan penduduk dengan tahun terkecil dan terbesar. Hasilnya dikirim lewat pointer.

## Kesimpulan

Prosedur memecah program menjadi bagian kecil dan mengirim hasil lewat parameter pointer (`*` pada deklarasi, `&` saat dipanggil). `struct` mengelompokkan data yang saling berkaitan dalam satu tipe.
