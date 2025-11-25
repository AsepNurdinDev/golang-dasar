package main

import (
	"fmt"
	"math"
)

func luasPersegi(s float64) float64 {
	return s * s
}

func luasSegitiga(alas, tinggi float64) float64 {
	return 0.5 * alas * tinggi
}

func luasLingkaran(jari float64) float64 {
	return math.Pi * jari * jari
}

func main() {
	fmt.Println("Luas persegi: ", luasPersegi(8))
	fmt.Println("Luas segitiga:", luasSegitiga(4, 7))
	fmt.Println("Luas lingkaran:", luasLingkaran(9))
}

