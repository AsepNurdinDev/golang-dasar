package main

import (
	"fmt"
)

// =====================================================
//  PROGRAM BELAJAR GOLANG DASAR
//  disusun secara terstruktur agar mudah dipahami
// =====================================================

func main() {

	showHeader()
	showMenu()

	fmt.Println("\nSilakan buka folder materi sesuai urutan belajar.")
	fmt.Println("Setiap folder berisi file .go dengan komentar lengkap.")
	fmt.Println("Selamat belajar dan semoga bermanfaat! 🚀")
}

// =====================================================
//  Fungsi untuk menampilkan header utama
// =====================================================

func showHeader() {
	fmt.Println("===============================================")
	fmt.Println("         PROGRAM PEMBELAJARAN GOLANG           ")
	fmt.Println("===============================================")
	fmt.Println("Materi ini disusun untuk pemula sampai mahir.")
	fmt.Println("Semua contoh dibuat ringkas dan mudah dipahami.")
}

// =====================================================
//  Menu Navigasi Materi
// =====================================================

func showMenu() {
	fmt.Println("📘  DAFTAR MATERI:")
	fmt.Println("-----------------------------------------------")
	fmt.Println("1. Variabel & Tipe Data")
	fmt.Println("   📁 /tipe-data/variabel/variabel.go")
	fmt.Println()
	fmt.Println("2. Array")
	fmt.Println("   📁 /tipe-data/array/array.go")
	fmt.Println()
	fmt.Println("3. Slice")
	fmt.Println("   📁 /tipe-data/slice/slice.go")
	fmt.Println()
	fmt.Println("4. Map")
	fmt.Println("   📁 /tipe-data/map/map.go  (akan dibuat)")
	fmt.Println()
	fmt.Println("5. Struct & Method")
	fmt.Println("   📁 /tipe-data/struct/struct.go (akan dibuat)")
	fmt.Println()
	fmt.Println("6. Pointer")
	fmt.Println("   📁 /tipe-data/pointer/pointer.go (akan dibuat)")
	fmt.Println()
	fmt.Println("7. Function")
	fmt.Println("   📁 /tipe-data/function/function.go (akan dibuat)")
	fmt.Println()
	fmt.Println("8. Interface")
	fmt.Println("   📁 /tipe-data/interface/interface.go (akan dibuat)")
	fmt.Println()
	fmt.Println("9. Concurrency")
	fmt.Println("   📁 /concurrency/ (goroutine, channel, mutex)")
	fmt.Println("-----------------------------------------------")
}
