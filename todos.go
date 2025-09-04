package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func cetakTodo() {
	var todos []string
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== To-Do List ===")
		fmt.Println("1. Lihat Tugas")
		fmt.Println("2. Tambah Tugas")
		fmt.Println("3. Hapus Tugas")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu: ")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			fmt.Println("\nDaftar Tugas:")
			if len(todos) == 0 {
				fmt.Println("(Belum ada tugas)")
			} else {
				for i, t := range todos {
					fmt.Printf("%d. %s\n", i+1, t)
				}
			}
		case "2":
			fmt.Print("Masukkan tugas baru: ")
			scanner.Scan()
			task := scanner.Text()
			todos = append(todos, task)
			fmt.Println("Tugas ditambahkan!")
		case "3":
			fmt.Println("Masukkan nomor tugas yang ingin dihapus:")
			for i, t := range todos {
				fmt.Printf("%d. %s\n", i+1, t)
			}
			scanner.Scan()
			numStr := scanner.Text()
			num, err := strconv.Atoi(numStr)
			if err != nil || num < 1 || num > len(todos) {
				fmt.Println("Nomor tidak valid")
				continue
			}
			todos = append(todos[:num-1], todos[num:]...)
			fmt.Println("Tugas berhasil dihapus!")
		case "4":
			fmt.Println("Keluar program...")
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}
