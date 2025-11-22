package main

import "fmt"

func main() {

	// =====================================================
	// 1. VARIABEL DENGAN TIPE DATA EXPLICIT
	// =====================================================
	var nama string = "Asep Nurdin" // deklarasi variabel dengan tipe string
	var umur int = 19               // deklarasi variabel dengan tipe int

	// =====================================================
	// 2. VARIABEL TANPA NILAI AWAL (ZERO VALUE)
	// =====================================================
	var alamat string // default: ""
	var tinggi int    // default: 0
	var aktif bool    // default: false

	// =====================================================
	// 3. SHORT VARIABLE DECLARATION ( := ) — paling sering dipakai
	// =====================================================
	pekerjaan := "Backend Developer" // Go otomatis menentukan tipe datanya
	ipk := 3.75

	// =====================================================
	// 4. MULTIPLE VARIABLE DECLARATION
	// =====================================================
	var a, b, c int = 1, 2, 3
	x, y, z := "Go", 10, true

	// =====================================================
	// 5. CONSTANT (CONST) — nilai tetap, tidak bisa diubah
	// =====================================================
	const APP_NAME = "Sistem Pembelajaran GO"
	const PI float32 = 3.14

	// =====================================================
	// 6. GROUPED VARIABLES — rapi untuk banyak variabel
	// =====================================================
	var (
		firstName = "Asep"
		lastName  = "Nurdin"
		kelas     = "Backend Engineering"
	)

	const (
		maxUser = 100
		version = "1.0.0"
	)

	// =====================================================
	// 7. TIPE DATA NUMERIK
	// =====================================================
	var angkaInt int = 42         // integer umum
	var angkaInt8 int8 = 120      // -128 sampai 127
	var angkaUint uint = 99       // unsigned (tidak negatif)
	var angkaFloat float64 = 12.5 // floating point

	// =====================================================
	// 8. TIPE DATA STRING (RUNE & BYTE)
	// =====================================================
	var huruf rune = 'A' // rune = int32, digunakan untuk karakter unicode
	var data byte = 65   // byte = uint8

	// =====================================================
	// 9. TIPE DATA BOOLEAN (true / false)
	// =====================================================
	var isAdmin bool = true

	// =====================================================
	// 10. NILAI YANG TIDAK DIGUNAKAN (_ UNDERSCORE)
	// =====================================================
	// digunakan untuk mengabaikan nilai (hindari error "unused variable")
	hasil, _ := tambah(5, 3) // hanya ambil hasil pertama, abaikan kedua

	// =====================================================
	// OUTPUT SEMUA DATA
	// =====================================================
	fmt.Println("\n===== OUTPUT DATA VARIABEL =====")

	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)
	fmt.Println("Alamat:", alamat)
	fmt.Println("Tinggi:", tinggi)
	fmt.Println("Aktif:", aktif)
	fmt.Println("Pekerjaan:", pekerjaan)
	fmt.Println("IPK:", ipk)

	fmt.Println("Multiple:", a, b, c, "|", x, y, z)
	fmt.Println("Const:", APP_NAME, PI)

	fmt.Println("Grouped:", firstName, lastName, kelas)
	fmt.Println("Numeric:", angkaInt, angkaInt8, angkaUint, angkaFloat)
	fmt.Println("Rune Byte:", huruf, data)
	fmt.Println("Boolean:", isAdmin)

	fmt.Println("Hasil dari fungsi tambah (pakai _):", hasil)
}

// fungsi sederhana untuk contoh penggunaan underscore
func tambah(a int, b int) (int, int) {
	return a + b, a - b
}
