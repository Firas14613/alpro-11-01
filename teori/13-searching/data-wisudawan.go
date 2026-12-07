package main

import "fmt"

const kapasitasWisudawan = 1000

type Wisudawan struct {
	nim      string
	nama     string
	eprt     int
	semester int
	ipk      float64
}

func isiData(data *[kapasitasWisudawan]Wisudawan, jumlah *int, valid *bool) {
	*valid = true
	for *jumlah < len(data) {
		var wisudawan Wisudawan
		if _, err := fmt.Scan(&wisudawan.nim); err != nil {
			*valid = false
			return
		}
		if wisudawan.nim == "none" {
			return
		}
		if _, err := fmt.Scan(&wisudawan.nama, &wisudawan.eprt, &wisudawan.semester, &wisudawan.ipk); err != nil {
			*valid = false
			return
		}

		data[*jumlah] = wisudawan
		(*jumlah)++
	}
}

func eprtTertinggi(data []Wisudawan) int {
	tertinggi := data[0].eprt
	for _, wisudawan := range data[1:] {
		if wisudawan.eprt > tertinggi {
			tertinggi = wisudawan.eprt
		}
	}
	return tertinggi
}

func ipkTerendah(data []Wisudawan) float64 {
	terendah := data[0].ipk
	for _, wisudawan := range data[1:] {
		if wisudawan.ipk < terendah {
			terendah = wisudawan.ipk
		}
	}
	return terendah
}

func rataRataSemester(data []Wisudawan) float64 {
	total := 0
	for _, wisudawan := range data {
		total += wisudawan.semester
	}
	return float64(total) / float64(len(data))
}

func main() {
	var data [kapasitasWisudawan]Wisudawan
	jumlah := 0
	valid := true
	isiData(&data, &jumlah, &valid)
	if !valid {
		fmt.Println("Input tidak valid")
		return
	}

	if jumlah == 0 {
		fmt.Println("Tidak ada data")
		return
	}

	dataAktif := data[:jumlah]
	fmt.Printf("EPRT tertinggi: %d\n", eprtTertinggi(dataAktif))
	fmt.Printf("IPK terendah: %.2f\n", ipkTerendah(dataAktif))
	fmt.Printf("Rata-rata semester: %.2f\n", rataRataSemester(dataAktif))
}
