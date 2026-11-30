// konversiSuhu.go
package main

import "fmt"

func konversiSuhu(c float64) (float64, float64, float64) {
	r := 0.8 * c
	f := 1.8*c + 32
	k := c + 273.15
	return r, f, k
}

func main() {
	var c float64
	fmt.Scan(&c)
	r, f, k := konversiSuhu(c)
	fmt.Printf("%.2f %.2f %.2f\n", r, f, k)
}