package main

import "fmt"

func setBitToOne(i uint, n int64) int64 {
	mask := int64(1) << i
	return n | mask
}

func setBitToZero(i uint, n int64) int64 {
	mask := int64(1) << i
	return n &^ mask
}

func main() {
	fmt.Println("----- установка 1-го бита в 1 -----")

	var n int64 = 25
	fmt.Printf("До изменения: %d %b\n", n, n)
	newN := setBitToOne(1, n)
	fmt.Printf("После изменения 1го бита на 1: %d %b\n", newN, newN)

	fmt.Println()

	fmt.Println("----- установка 0-го бита в 0 -----")

	n = 5
	fmt.Printf("До изменения: %d %b\n", n, n)
	newN = setBitToZero(0, n)
	fmt.Printf("После изменения 0го бита на 0: %d %b\n", newN, newN)
}
