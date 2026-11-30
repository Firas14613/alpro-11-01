// tugasContoh.go
package main

import "fmt"

func luasSegitiga(alas, tinggi int) float64 {
	return float64(alas*tinggi) / 2
}

func main() {
	var n int
	if dibaca, _ := fmt.Scan(&n); dibaca != 1 {
		return
	}
	for i := 0; i < n; i++ {
		var alas, tinggi int
		dibaca, _ := fmt.Scan(&alas, &tinggi)
		if dibaca != 2 {
			return
		}
		luas := luasSegitiga(alas, tinggi)
		fmt.Printf("%.1f\n", luas)
	}
}