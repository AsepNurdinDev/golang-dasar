package main

import "fmt"

func main() {

	// =====================================================
	// 1. PENGERTIAN SLICE
	// =====================================================
	// Slice adalah struktur data seperti array,
	// tapi panjangnya bisa berubah (dynamic)
	// dan paling sering dipakai di Golang.

	fmt.Println("=== 1. SLICE DASAR ===")

	slice1 := []int{10, 20, 30, 40}
	fmt.Println("Slice1:", slice1)
	fmt.Println("Panjang:", len(slice1)) // jumlah elemen
	fmt.Println("Kapasitas:", cap(slice1)) // kapasitas internal slice


	// =====================================================
	// 2. MEMBUAT SLICE DARI ARRAY
	// =====================================================
	fmt.Println("\n=== 2. SLICE DARI ARRAY ===")

	array := [5]int{100, 200, 300, 400, 500}

	slice2 := array[1:4] // ambil elemen index 1 sampai 3
	fmt.Println("Array:", array)
	fmt.Println("Slice2:", slice2)


	// =====================================================
	// 3. SLICING (MEMOTONG SLICE)
	// =====================================================
	fmt.Println("\n=== 3. SLICING ===")

	s1 := slice1[1:]   // dari index 1 sampai akhir
	s2 := slice1[:2]   // dari awal sampai index 1
	s3 := slice1[1:3]  // dari index 1 sampai 2

	fmt.Println("slice1:", slice1)
	fmt.Println("s1:", s1)
	fmt.Println("s2:", s2)
	fmt.Println("s3:", s3)


	// =====================================================
	// 4. APPEND — MENAMBAH ELEMEN KE SLICE
	// =====================================================
	fmt.Println("\n=== 4. APPEND ===")

	sliceAppend := []int{1, 2, 3}
	sliceAppend = append(sliceAppend, 4)
	sliceAppend = append(sliceAppend, 5, 6, 7)

	fmt.Println("Setelah append:", sliceAppend)


	// =====================================================
	// 5. COPY SLICE (AGAR TIDAK SALING TERPENGARUH)
	// =====================================================
	fmt.Println("\n=== 5. COPY SLICE ===")

	source := []string{"A", "B", "C"}
	target := make([]string, len(source))

	copy(target, source)

	target[1] = "X" // ubah target, source tidak berubah

	fmt.Println("Source:", source)
	fmt.Println("Target:", target)


	// =====================================================
	// 6. MAKE SLICE (MEMBUAT SLICE DENGAN KAPASITAS)
	// =====================================================
	fmt.Println("\n=== 6. MAKE SLICE ===")

	// make([]tipe, panjang, kapasitas)
	data := make([]int, 3, 5)
	data[0] = 10
	data[1] = 20
	data[2] = 30

	fmt.Println("Slice dari make:", data)
	fmt.Println("Panjang:", len(data))
	fmt.Println("Kapasitas:", cap(data))


	// =====================================================
	// 7. SLICE & PERUBAHAN NILAI (SHARE MEMORY)
	// =====================================================
	fmt.Println("\n=== 7. SLICE SHARE MEMORY ===")

	base := []int{1, 2, 3, 4}
	child := base[1:3] // [2,3]

	child[0] = 99 // mengubah child -> base juga berubah!

	fmt.Println("Base:", base)
	fmt.Println("Child:", child)


	// =====================================================
	// 8. CONTOH KASUS: MENCARI ANGKA GANJIL
	// =====================================================
	fmt.Println("\n=== 8. KASUS: FILTER ANGKA GANJIL ===")

	angka := []int{1, 2, 3, 4, 5, 6, 7}
	ganjil := []int{}

	for _, a := range angka {
		if a%2 != 0 {
			ganjil = append(ganjil, a)
		}
	}

	fmt.Println("Data awal:", angka)
	fmt.Println("Angka ganjil:", ganjil)


	// =====================================================
	// 9. CONTOH KASUS: HAPUS DATA DARI SLICE
	// =====================================================
	fmt.Println("\n=== 9. KASUS: HAPUS DATA ===")

	hapusData := []int{10, 20, 30, 40, 50}

	// Hapus index ke-2 (nilai 30)
	indexHapus := 2
	hapusData = append(hapusData[:indexHapus], hapusData[indexHapus+1:]...)

	fmt.Println("Setelah hapus index 2:", hapusData)


	// =====================================================
	// 10. CONTOH KASUS KOMPLEKS:
	//     CRUD DATA MAHASISWA MENGGUNAKAN SLICE
	// =====================================================
	fmt.Println("\n=== 10. KASUS KOMPLEKS: CRUD MAHASISWA ===")

	mahasiswa := []string{"Asep", "Budi", "Cici"}

	// CREATE - tambah mahasiswa
	mahasiswa = append(mahasiswa, "Dedi")

	// READ - tampilkan
	fmt.Println("Data mahasiswa:", mahasiswa)

	// UPDATE - ubah data index ke-1
	mahasiswa[1] = "Budi Update"

	// DELETE - hapus index ke-0
	indexDel := 0
	mahasiswa = append(mahasiswa[:indexDel], mahasiswa[indexDel+1:]...)

	fmt.Println("Setelah CRUD:", mahasiswa)


	// =====================================================
	// 11. ADVANCED: SPLIT DATA PER-BATCH
	// =====================================================
	fmt.Println("\n=== 11. SPLIT SLICE PER BATCH ===")

	dataBatch := []int{1,2,3,4,5,6,7,8,9}
	batchSize := 3

	for i := 0; i < len(dataBatch); i += batchSize {
		end := i + batchSize
		if end > len(dataBatch) {
			end = len(dataBatch)
		}
		batch := dataBatch[i:end]
		fmt.Println("Batch:", batch)
	}
}
