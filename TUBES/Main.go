package main

import (
	"fmt"
	"strings"
)

type Peserta struct {
	ID            int
	Nama          string
	TanggalDaftar string
	BidangMinat   string
}

const MAX = 100

var daftarPeserta [MAX]Peserta
var jumlahPeserta int

func main() {

	pilihan := 0

	for pilihan != 8 {

		fmt.Println("\n+++ KursusIn +++")
		fmt.Println("1. Tambah Peserta")
		fmt.Println("2. Ubah Peserta")
		fmt.Println("3. Hapus Peserta")
		fmt.Println("4. Cari Peserta")
		fmt.Println("5. Urutkan Peserta")
		fmt.Println("6. Statistik")
		fmt.Println("7. Tampilkan Semua")
		fmt.Println("8. Keluar")

		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			tambahPeserta(&daftarPeserta, &jumlahPeserta)
		} else if pilihan == 2 {
			ubahPeserta(&daftarPeserta, jumlahPeserta)
		} else if pilihan == 3 {
			hapusPeserta(&daftarPeserta, &jumlahPeserta)
		} else if pilihan == 4 {
			cariPeserta(daftarPeserta, jumlahPeserta)
		} else if pilihan == 5 {
			menuSorting(&daftarPeserta, jumlahPeserta)
		} else if pilihan == 6 {
			statistikPeserta(daftarPeserta, jumlahPeserta)
		} else if pilihan == 7 {
			tampilkanPeserta(daftarPeserta, jumlahPeserta)
		} else if pilihan == 8 {
			fmt.Println("Program selesai.")
		} else {
			fmt.Println("Menu tidak valid.")
		}
	}
}

func tambahPeserta(data *[MAX]Peserta, n *int) {

	if *n >= MAX {

		fmt.Println("Data penuh.")

	} else {

		fmt.Print("Masukkan ID: ")
		fmt.Scan(&data[*n].ID)

		fmt.Print("Masukkan Nama: ")
		fmt.Scan(&data[*n].Nama)

		fmt.Print("Masukkan Tanggal Daftar: ")
		fmt.Scan(&data[*n].TanggalDaftar)

		fmt.Print("Masukkan Bidang Minat: ")
		fmt.Scan(&data[*n].BidangMinat)

		*n = *n + 1

		fmt.Println("Peserta berhasil ditambahkan.")
	}
}

func tampilkanPeserta(data [MAX]Peserta, n int) {

	if n == 0 {

		fmt.Println("Belum ada peserta.")

	} else {

		fmt.Println("\n=== Daftar Peserta ===")

		for i := 0; i < n; i++ {

			fmt.Printf("%d. ID: %d | Nama: %s | Tanggal: %s | Bidang: %s\n",
				i+1,
				data[i].ID,
				data[i].Nama,
				data[i].TanggalDaftar,
				data[i].BidangMinat)
		}
	}
}

func ubahPeserta(data *[MAX]Peserta, n int) {

	var idx int

	tampilkanPeserta(*data, n)

	if n == 0 {

		fmt.Println("Data kosong.")

	} else {

		fmt.Print("Masukkan index yang ingin diubah: ")
		fmt.Scan(&idx)

		idx--

		if idx >= 0 && idx < n {

			fmt.Print("Masukkan ID baru: ")
			fmt.Scan(&data[idx].ID)

			fmt.Print("Masukkan Nama baru: ")
			fmt.Scan(&data[idx].Nama)

			fmt.Print("Masukkan Tanggal baru: ")
			fmt.Scan(&data[idx].TanggalDaftar)

			fmt.Print("Masukkan Bidang baru: ")
			fmt.Scan(&data[idx].BidangMinat)

			fmt.Println("Data berhasil diubah.")

		} else {

			fmt.Println("Index tidak valid.")
		}
	}
}

func hapusPeserta(data *[MAX]Peserta, n *int) {

	var idx int

	tampilkanPeserta(*data, *n)

	if *n == 0 {

		fmt.Println("Data kosong.")

	} else {

		fmt.Print("Masukkan index yang ingin dihapus: ")
		fmt.Scan(&idx)

		idx--

		if idx >= 0 && idx < *n {

			for i := idx; i < *n-1; i++ {
				data[i] = data[i+1]
			}

			*n = *n - 1

			fmt.Println("Data berhasil dihapus.")

		} else {

			fmt.Println("Index tidak valid.")
		}
	}
}

func cariPeserta(data [MAX]Peserta, n int) {

	var pilihan int
	var keyword string

	if n == 0 {

		fmt.Println("Data kosong.")

	} else {

		fmt.Println("\n1. Cari Nama")
		fmt.Println("2. Cari Bidang Minat")

		fmt.Print("Pilih pencarian: ")
		fmt.Scan(&pilihan)

		fmt.Print("Masukkan keyword: ")
		fmt.Scan(&keyword)

		keyword = strings.ToLower(keyword)

		fmt.Println("\n=== Sequential Search ===")

		ketemu := false

		for i := 0; i < n; i++ {

			if pilihan == 1 {

				if strings.ToLower(data[i].Nama) == keyword {

					fmt.Printf("ID: %d | Nama: %s | Bidang: %s\n",
						data[i].ID,
						data[i].Nama,
						data[i].BidangMinat)

					ketemu = true
				}

			} else if pilihan == 2 {

				if strings.ToLower(data[i].BidangMinat) == keyword {

					fmt.Printf("ID: %d | Nama: %s | Bidang: %s\n",
						data[i].ID,
						data[i].Nama,
						data[i].BidangMinat)

					ketemu = true
				}
			}
		}

		if ketemu == false {
			fmt.Println("Data tidak ditemukan.")
		}

		insertionSortAscending(&data, n)

		if pilihan == 1 {

			fmt.Println("\n=== Binary Search ===")

			kiri := 0
			kanan := n - 1
			ditemukan := false

			for kiri <= kanan {

				tengah := (kiri + kanan) / 2

				nilai := strings.ToLower(data[tengah].Nama)

				if nilai == keyword {

					fmt.Printf("ID: %d | Nama: %s | Bidang: %s\n",
						data[tengah].ID,
						data[tengah].Nama,
						data[tengah].BidangMinat)

					ditemukan = true

					kiri = kanan + 1

				} else if nilai < keyword {

					kiri = tengah + 1

				} else {

					kanan = tengah - 1
				}
			}

			if ditemukan == false {
				fmt.Println("Data tidak ditemukan.")
			}

		} else {

			fmt.Println("\nBinary Search hanya digunakan untuk pencarian nama.")
		}
	}
}

func menuSorting(data *[MAX]Peserta, n int) {

	var metode int
	var urutan int

	if n == 0 {

		fmt.Println("Data kosong.")

	} else {

		fmt.Println("\n1. Selection Sort ID")
		fmt.Println("2. Insertion Sort Nama")

		fmt.Print("Pilih metode: ")
		fmt.Scan(&metode)

		fmt.Println("\n1. Ascending")
		fmt.Println("2. Descending")

		fmt.Print("Pilih urutan: ")
		fmt.Scan(&urutan)

		if metode == 1 {

			if urutan == 1 {
				selectionSortAscending(data, n)
			} else {
				selectionSortDescending(data, n)
			}

		} else if metode == 2 {

			if urutan == 1 {
				insertionSortAscending(data, n)
			} else {
				insertionSortDescending(data, n)
			}
		}

		fmt.Println("Data berhasil diurutkan.")

		tampilkanPeserta(*data, n)
	}
}

func selectionSortAscending(data *[MAX]Peserta, n int) {

	for i := 0; i < n-1; i++ {

		min := i

		for j := i + 1; j < n; j++ {

			if data[j].ID < data[min].ID {
				min = j
			}
		}

		temp := data[i]
		data[i] = data[min]
		data[min] = temp
	}
}

func selectionSortDescending(data *[MAX]Peserta, n int) {

	for i := 0; i < n-1; i++ {

		max := i

		for j := i + 1; j < n; j++ {

			if data[j].ID > data[max].ID {
				max = j
			}
		}

		temp := data[i]
		data[i] = data[max]
		data[max] = temp
	}
}

func insertionSortAscending(data *[MAX]Peserta, n int) {

	for i := 1; i < n; i++ {

		kunci := data[i]
		j := i - 1

		for j >= 0 &&
			strings.ToLower(data[j].Nama) >
				strings.ToLower(kunci.Nama) {

			data[j+1] = data[j]
			j--
		}

		data[j+1] = kunci
	}
}

func insertionSortDescending(data *[MAX]Peserta, n int) {

	for i := 1; i < n; i++ {

		kunci := data[i]
		j := i - 1

		for j >= 0 &&
			strings.ToLower(data[j].Nama) <
				strings.ToLower(kunci.Nama) {

			data[j+1] = data[j]
			j--
		}

		data[j+1] = kunci
	}
}

func statistikPeserta(data [MAX]Peserta, n int) {

	if n == 0 {

		fmt.Println("Belum ada peserta.")

	} else {

		web := 0
		uiux := 0
		dataScience := 0
		cyber := 0
		lainnya := 0

		for i := 0; i < n; i++ {

			bidang := strings.ToLower(data[i].BidangMinat)

			if bidang == "web" {

				web++

			} else if bidang == "uiux" {

				uiux++

			} else if bidang == "datascience" {

				dataScience++

			} else if bidang == "cyber" {

				cyber++

			} else {

				lainnya++
			}
		}

		fmt.Println("\n+++ Statistik KursusIn +++")

		fmt.Println("Web Development :", web)
		fmt.Println("UI/UX :", uiux)
		fmt.Println("Data Science :", dataScience)
		fmt.Println("Cyber Security :", cyber)
		fmt.Println("Lainnya :", lainnya)

		fmt.Println("\nTotal Peserta Aktif :", n)
	}
}