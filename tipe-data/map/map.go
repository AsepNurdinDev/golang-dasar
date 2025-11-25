package main

import "fmt"

func main() {
	var ayam map[string]int
	ayam = map[string]int{}

	ayam["januari"] = 50

	fmt.Println("januari", ayam["januari"])
}
