package main

import "fmt"

func main() {
	const (
		square         = "kotak"
		isToday  bool  = true
		numeric  uint8 = 1
		floatNum       = 3.25
	)

	dst := [...]string{
		"APEL",
		"ANGGUR",
	}

	var mahasiswa = map[string]int{
		"Asep": 1,
		"Nurdi": 2,
		"Anisa": 3,
	}

	delete(mahasiswa, "Anisa")

	for key, val := range mahasiswa {
		fmt.Println(key, " \t:", val)
	}
	fmt.Println(mahasiswa)

	fmt.Println(len(dst))

	fmt.Printf("Square: %s\n", square)
	fmt.Print("isToday: \n",isToday)
	fmt.Print("numeric: \n", numeric)
	fmt.Print("floatNum: \n", floatNum)
}