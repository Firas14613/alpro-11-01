package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		pI := puluhan(A[i])
		pMax := puluhan(A[idxMax])
		if pI > pMax || (pI == pMax && A[i] > A[idxMax]) {
			idxMax = i
		}
	}
	return idxMax
}

func idxPuluhanMin(A arrInt, n int) int {
	idxMin := 0
	for i := 1; i < n; i++ {
		pI := puluhan(A[i])
		pMin := puluhan(A[idxMin])
		if pI < pMin || (pI == pMin && A[i] < A[idxMin]) {
			idxMin = i
		}
	}
	return idxMin
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)
	if n < 1 {
		return
	}
	if n > 100 {
		n = 100
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	iMax := idxPuluhanMax(A, n)
	iMin := idxPuluhanMin(A, n)

	fmt.Printf("Digit puluhan terbesar: %d\n", A[iMax])
	fmt.Printf("Digit puluhan terkecil: %d\n", A[iMin])
}