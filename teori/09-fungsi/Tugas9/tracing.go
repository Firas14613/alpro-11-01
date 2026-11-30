// tracing.go
package main

import "fmt"

func tambah(x, y int) int {
	x = x + y
	return x
}

func totalBayar(subtotal int) int {
	if subtotal >= 100000 {
		return subtotal - subtotal/10
	}
	return subtotal
}

func main() {
	a := 4
	b := tambah(a, 2)
	fmt.Println(a, b)

	a = tambah(b, 3)
	fmt.Println(a, b)

	fmt.Println("Total bayar untuk subtotal Rp99.999:", totalBayar(99999))
	fmt.Println("Total bayar untuk subtotal Rp100.000:", totalBayar(100000))
}
