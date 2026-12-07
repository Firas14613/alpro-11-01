package main

import "fmt"

func minimum(T []int) int {
	min := T[0]
	for _, v := range T[1:] {
		if v < min {
			min = v
		}
	}
	return min
}

func minimumProsedur(T []int, hasil *int) {
	*hasil = T[0]
	for _, v := range T[1:] {
		if v < *hasil {
			*hasil = v
		}
	}
}

const nMax = 1000

type TabInt [nMax]int

func main() {
	data := TabInt{18, 7, 25, 7, 12, 31}
	n := 6
	aktif := data[:n]

	fmt.Println("Versi fungsi:", minimum(aktif))

	var hasil int
	minimumProsedur(aktif, &hasil)
	fmt.Println("Versi prosedur:", hasil)
}
