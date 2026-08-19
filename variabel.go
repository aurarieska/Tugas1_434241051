package main

import "fmt"

func Variabel() {
	fmt.Println("2. Variabel dan Struktur Data")
	//Deklarasi lima variabel dengan tipe berbeda: string, int, float64, bool, dan slice
	var var1 string = "ini contoh string"
	var var2 int = 31
	var var3 float64 = 17.845
	var var4 bool = true
	var var5 []int = []int{1,2,33,4665,9}
	fmt.Println(var1)
	fmt.Println(var2)
	fmt.Println(var3)
	fmt.Println(var4)
	fmt.Println(var5)

	// Sebuah map untuk menyimpan data mahasiswa, dengan nama sebagai kunci dan nilai sebagai isinya
	mahasiswa := make (map[string]int)
	mahasiswa["Aura"] = 100
	/*
	jadi, perbedaannya
	var : bisa diisi saat inisialisasi
	map : harus diinisialisasi dulu baru bisa diiso
	*/

	// Operasi pada map: menambah, membaca dengan pengecekan keberadaan, menghapus, dan menelusuri seluruh isinya
	// menambah
	mahasiswa["Rieska"] = 90
	mahasiswa["Maharani"] = 97
	mahasiswa["Mingyu"] = 70
	mahasiswa["Jimin"] = 63

	// membaca
	fmt.Println(mahasiswa["Aura"])
	fmt.Println(mahasiswa["Mingyu"])

	// pengecekan key --> apakah suatu key punya value atau tidak, serta apa isi valuenya
	nilai, ditemukan := mahasiswa["Aura"]
	if ditemukan {
		fmt.Println("Key ditemukan, nilainya adalah:", nilai)
	} else {
		fmt.Println("Key tidak ditemukan.")
	}
} 
