package main

import "fmt"

func main() {

	// =====================================================
	// 1. TIPE DATA PRIMITIF
	// =====================================================

	var nama string = "Asep"  // tipe string
	var umur int = 19         // integer
	var tinggi float64 = 170.5 // float
	var sudahLulus bool = false // boolean

	fmt.Println("=== TIPE DATA PRIMITIF ===")
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)
	fmt.Println("Tinggi:", tinggi)
	fmt.Println("Sudah Lulus:", sudahLulus)


	// =====================================================
	// 2. ARRAY (jumlah data tetap)
	// =====================================================
	// Array = kumpulan data dengan panjang tetap
	// Note: Panjang array TIDAK bisa diubah.

	var nilai [3]int = [3]int{80, 85, 90}

	// Akses nilai array pakai index (dimulai dari 0)
	fmt.Println("\n=== ARRAY DASAR ===")
	fmt.Println("Nilai ke-1:", nilai[0])
	fmt.Println("Nilai ke-2:", nilai[1])
	fmt.Println("Nilai ke-3:", nilai[2])

	// Ubah elemen array
	nilai[1] = 95
	fmt.Println("Nilai setelah diubah:", nilai)


	// =====================================================
	// 3. ARRAY TANPA INISIALISASI PANJANG
	// =====================================================
	angka := [...]int{10, 20, 30, 40} // panjang otomatis
	fmt.Println("\n=== ARRAY PANJANG OTOMATIS ===")
	fmt.Println("Angka:", angka)


	// =====================================================
	// 4. PERULANGAN ARRAY
	// =====================================================
	fmt.Println("\n=== LOOPING ARRAY ===")

	for i := 0; i < len(nilai); i++ {
		fmt.Println("Index:", i, "=", nilai[i])
	}

	// Loop versi lebih ringkas
	for index, value := range angka {
		fmt.Println("Index:", index, "Value:", value)
	}


	// =====================================================
	// 5. CONTOH KASUS: HITUNG RATA-RATA NILAI
	// =====================================================
	scores := [...]int{80, 90, 85, 95, 100}

	total := 0
	for _, s := range scores {
		total += s
	}

	rata := float64(total) / float64(len(scores))

	fmt.Println("\n=== CONTOH KASUS: RATA-RATA NILAI ===")
	fmt.Println("Data nilai:", scores)
	fmt.Println("Total:", total)
	fmt.Println("Rata-rata:", rata)


	// =====================================================
	// 6. CONTOH KASUS: CEK NILAI TERTINGGI
	// =====================================================
	tertinggi := scores[0]

	for _, s := range scores {
		if s > tertinggi {
			tertinggi = s
		}
	}

	fmt.Println("\n=== CONTOH KASUS: NILAI TERTINGGI ===")
	fmt.Println("Nilai tertinggi:", tertinggi)
}
