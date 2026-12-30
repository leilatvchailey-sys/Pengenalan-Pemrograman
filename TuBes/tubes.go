package main

import "fmt"

func main() {

	var namaKreator, levelKreator, judulKonten, kontenTertinggi, statusFYP, mulai string
	var jumlahKonten, i, views, jumlahGift, totalViews, totalKontenFYP int
	var persenPotongan, pendapatanKotor, bonusFYP, potonganPlatform, pendapatanBersih float64
	var totalPendapatanBersih, pendapatanTertinggi float64
	var isFYP, inputValid bool

	mulai = "y"

	for mulai == "y" || mulai == "Y" {
		fmt.Println("=======================================================")
		fmt.Println("   SIMULATOR MONETISASI KONTEN KREATOR & LIVE STREAM   ")
		fmt.Println("=======================================================")

		fmt.Print("Masukkan Nama Kreator (gunakan_underscore_tanpa_spasi): ")
		fmt.Scanln(&namaKreator)

		inputValid = false
		for !inputValid {
			fmt.Print("Pilih Level Kreator (Pemula / Rising / Partner): ")
			fmt.Scanln(&levelKreator)

			if levelKreator == "Pemula" || levelKreator == "pemula" {
				persenPotongan = 0.20
				inputValid = true
			} else if levelKreator == "Rising" || levelKreator == "rising" {
				persenPotongan = 0.15
				inputValid = true
			} else if levelKreator == "Partner" || levelKreator == "partner" {
				persenPotongan = 0.10
				inputValid = true
			} else {
				fmt.Println("Error: Level tidak valid! Ketik Pemula, Rising, atau Partner.")
			}
		}

		inputValid = false
		for !inputValid {
			fmt.Print("Masukkan jumlah konten/live yang ingin dihitung: ")
			fmt.Scanln(&jumlahKonten)

			if jumlahKonten > 0 {
				inputValid = true
			} else {
				fmt.Println("Error: Jumlah konten harus lebih dari 0!")
			}
		}

		totalViews = 0
		totalKontenFYP = 0
		totalPendapatanBersih = 0
		pendapatanTertinggi = -1
		kontenTertinggi = "-"

		for i = 1; i <= jumlahKonten; i++ {
			fmt.Println("--- Data Konten / Live ke-", i, "---")
			fmt.Print("Judul Konten (gunakan_underscore_tanpa_spasi): ")
			fmt.Scanln(&judulKonten)

			inputValid = false
			for !inputValid {
				fmt.Print("Jumlah Penonton (Views): ")
				fmt.Scanln(&views)
				if views >= 0 {
					inputValid = true
				} else {
					fmt.Println("Error: Jumlah penonton tidak boleh negatif!")
				}
			}

			inputValid = false
			for !inputValid {
				fmt.Print("Jumlah Virtual Gift (Koin): ")
				fmt.Scanln(&jumlahGift)
				if jumlahGift >= 0 {
					inputValid = true
				} else {
					fmt.Println("Error: Jumlah gift tidak boleh negatif!")
				}
			}

			inputValid = false
			for !inputValid {
				fmt.Print("Apakah konten masuk FYP/Viral? (y/n): ")
				fmt.Scanln(&statusFYP)
				if statusFYP == "y" || statusFYP == "Y" {
					isFYP = true
					inputValid = true
				} else if statusFYP == "n" || statusFYP == "N" {
					isFYP = false
					inputValid = true
				} else {
					fmt.Println("Error: Input tidak valid! Ketik y atau n.")
				}
			}

			pendapatanKotor = (float64(views) * 15.0) + (float64(jumlahGift) * 500.0)

			if isFYP {
				bonusFYP = 50000.0
				totalKontenFYP = totalKontenFYP + 1
			} else {
				bonusFYP = 0.0
			}

			pendapatanKotor = pendapatanKotor + bonusFYP
			potonganPlatform = pendapatanKotor * persenPotongan
			pendapatanBersih = pendapatanKotor - potonganPlatform

			totalViews = totalViews + views
			totalPendapatanBersih = totalPendapatanBersih + pendapatanBersih

			if pendapatanBersih > pendapatanTertinggi {
				pendapatanTertinggi = pendapatanBersih
				kontenTertinggi = judulKonten
			}

			fmt.Printf("-> Pendapatan Bersih Konten '%s': Rp %.2f\n", judulKonten, pendapatanBersih)
		}

		fmt.Println("\n=======================================================")
		fmt.Println("            REKAPITULASI PENDAPATAN KREATOR            ")
		fmt.Println("=======================================================")
		fmt.Printf("Nama Kreator            : %s\n", namaKreator)
		fmt.Printf("Level Akun              : %s (Potongan %.0f%%)\n", levelKreator, persenPotongan*100)
		fmt.Printf("Total Konten Dihitung   : %d konten (%d masuk FYP)\n", jumlahKonten, totalKontenFYP)
		fmt.Printf("Total Penonton (Views)  : %d views\n", totalViews)
		fmt.Printf("Konten Paling Cuan      : %s (Rp %.2f)\n", kontenTertinggi, pendapatanTertinggi)
		fmt.Printf("TOTAL GAJI BERSIH       : Rp %.2f\n", totalPendapatanBersih)
		fmt.Println("=======================================================")

		inputValid = false
		for !inputValid {
			fmt.Print("\nHitung simulasi untuk kreator lain? (y/n): ")
			fmt.Scanln(&mulai)
			if mulai == "y" || mulai == "Y" || mulai == "n" || mulai == "N" {
				inputValid = true
			} else {
				fmt.Println("Error: Ketik y untuk lanjut atau n untuk selesai.")
			}
		}
	}

	fmt.Println("Program selesai. Terima kasih!")
}
