package main

import "fmt"

func main() {
	// Data zona dan tarif per kg (array)
	namaZona := [3]string{"Dalam Kota", "Antar Kota", "Luar Pulau"}
	tarifZona := [3]float64{8000, 15000, 30000}

	const batasDiskon int = 5
	const persenDiskon float64 = 5

	var ulang string = "y"

	fmt.Println("=== KALKULATOR ONGKOS KIRIM & DISKON PAKET ===")

	for ulang == "y" || ulang == "Y" {
		var berat float64
		var jumlah, zona int
		var sampah string
		var valid bool

		// Input berat dengan validasi
		valid = false
		for !valid {
			fmt.Print("\nMasukkan berat paket (kg): ")
			_, err := fmt.Scan(&berat)
			if err != nil {
				fmt.Scan(&sampah) // buang input yang salah
				fmt.Println("Error: berat harus berupa angka.")
			} else if berat <= 0 {
				fmt.Println("Error: berat harus lebih besar dari 0.")
			} else {
				valid = true
			}
		}

		// Input zona dengan validasi
		valid = false
		for !valid {
			fmt.Println("\nPilih zona pengiriman:")
			for i := 0; i < 3; i++ {
				fmt.Printf("%d. %s (Rp%.0f/kg)\n", i+1, namaZona[i], tarifZona[i])
			}
			fmt.Print("Pilihan (1-3): ")
			_, err := fmt.Scan(&zona)
			if err != nil {
				fmt.Scan(&sampah)
				fmt.Println("Error: pilihan harus berupa angka 1-3.")
			} else if zona < 1 || zona > 3 {
				fmt.Println("Error: pilihan zona tidak ada di menu.")
			} else {
				valid = true
			}
		}

		// Input jumlah paket dengan validasi
		valid = false
		for !valid {
			fmt.Print("\nMasukkan jumlah paket: ")
			_, err := fmt.Scan(&jumlah)
			if err != nil {
				fmt.Scan(&sampah)
				fmt.Println("Error: jumlah harus berupa bilangan bulat.")
			} else if jumlah <= 0 {
				fmt.Println("Error: jumlah harus lebih besar dari 0.")
			} else {
				valid = true
			}
		}

		// Perhitungan biaya (percabangan zona)
		var tarif float64
		var namaPilihan string
		if zona == 1 {
			tarif = tarifZona[0]
			namaPilihan = namaZona[0]
		} else if zona == 2 {
			tarif = tarifZona[1]
			namaPilihan = namaZona[1]
		} else {
			tarif = tarifZona[2]
			namaPilihan = namaZona[2]
		}

		subtotal := tarif * berat * float64(jumlah)

		// Percabangan diskon
		var diskon float64 = 0
		if jumlah >= batasDiskon {
			diskon = subtotal * persenDiskon / 100
		}
		total := subtotal - diskon

		// Output rincian
		fmt.Println("\n------------- RINCIAN BIAYA -------------")
		fmt.Printf("Zona          : %s\n", namaPilihan)
		fmt.Printf("Berat paket   : %.2f kg\n", berat)
		fmt.Printf("Jumlah paket  : %d\n", jumlah)
		fmt.Printf("Tarif per kg  : Rp%.0f\n", tarif)
		fmt.Printf("Subtotal      : Rp%.0f\n", subtotal)
		if diskon > 0 {
			fmt.Printf("Diskon %.0f%%    : -Rp%.0f\n", persenDiskon, diskon)
		} else {
			fmt.Printf("Diskon        : Rp0 (min. %d paket untuk diskon)\n", batasDiskon)
		}
		fmt.Printf("TOTAL BAYAR   : Rp%.0f\n", total)
		fmt.Println("-----------------------------------------")

		// Hitung lagi?
		fmt.Print("\nHitung lagi? (y/n): ")
		fmt.Scan(&ulang)
	}

	fmt.Println("\nTerima kasih. Selesai.")
}
