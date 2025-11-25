package main

import "fmt"

type Biodata struct {
	Nama   string
	Umur   int64
	Alamat string
	Status string
}

func main() {
	var b = Biodata{}

	b.Nama = "Asep"
	b.Umur = 19
	b.Alamat = "Garut"
	b.Status = "Mahasiswa"

	fmt.Println("Nama :", b.Nama)
	fmt.Println("Umur :", b.Umur)
	fmt.Println("Alamat :", b.Alamat)
	fmt.Println("Status :", b.Status)
}