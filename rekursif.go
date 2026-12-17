package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

var data []string

func ReadTxtFile(filePath string) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	r := bufio.NewReader(file)
	var lines []string
	for {
		line, err := r.ReadString('\n')
		cleaned := strings.TrimSpace(line)
		if cleaned != "" {
			lines = append(lines, cleaned)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return lines, nil
}

func lcsRec(a, b string, i, j int, memo map[[2]int]int) int {
	if i == len(a) || j == len(b) {
		return 0
	}
	key := [2]int{i, j}
	if v, ok := memo[key]; ok {
		return v
	}
	var res int
	if a[i] == b[j] {
		res = 1 + lcsRec(a, b, i+1, j+1, memo)
	} else {
		r1 := lcsRec(a, b, i+1, j, memo)
		r2 := lcsRec(a, b, i, j+1, memo)
		if r1 > r2 {
			res = r1
		} else {
			res = r2
		}
	}
	memo[key] = res
	return res
}

func sequenceRec(a, b string) float64 {
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return 0
	}
	if n == 0 || m == 0 {
		return 1
	}
	if a == b {
		return 0
	}
	mx := n
	if m > mx {
		mx = m
	}
	memo := make(map[[2]int]int)
	lcs := lcsRec(a, b, 0, 0, memo)
	return 1.0 - float64(lcs)/float64(mx)
}

func cMutAllRec(s []string, idx int, parent string) float64 {
	if idx >= len(s) {
		return 0
	}
	return sequenceRec(parent, s[idx]) + cMutAllRec(s, idx+1, parent)
}

func cMutAll(s []string) float64 {
	if len(s) < 2 {
		return 0
	}
	return cMutAllRec(s, 1, s[0]) / float64(len(s)-1)
}

func pairSumRec(s []string, i, j int) float64 {
	if i >= len(s) {
		return 0
	}
	if j >= len(s) {
		return pairSumRec(s, i+1, i+2)
	}
	return sequenceRec(s[i], s[j]) + pairSumRec(s, i, j+1)
}

func cMutOneToAll(s []string) float64 {
	if len(s) < 2 {
		return 0
	}
	count := len(s) * (len(s) - 1) / 2
	if count == 0 {
		return 0
	}
	return pairSumRec(s, 0, 1) / float64(count)
}

func konfirmasi(pesan string) bool {
	var input string
	for {
		fmt.Printf("%s (y/n): ", pesan)
		fmt.Scan(&input)
		switch strings.ToLower(strings.TrimSpace(input)) {
		case "y":
			return true
		case "n":
			return false
		}
		fmt.Println("Input tidak valid! Harap masukkan 'y' atau 'n'.")
	}
}

func main() {
	var err error
	data, err = ReadTxtFile("data.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Data berhasil masuk dengan jumlah :", len(data))

	for {
		var opA int
		fmt.Printf("Masukan Banyak Data Operasi (1 - %d, 0 = keluar): ", len(data))
		fmt.Scan(&opA)
		if opA <= 0 || opA > len(data) {
			fmt.Println("Selesai / input tidak valid.")
			break
		}

		fmt.Println("Pilih Proses :")
		fmt.Println("A. Cek Tingkat Mutasi Keseluruhan (1 -> n, parent = elemen pertama)")
		fmt.Println("B. Cek Tingkat Mutasi Semua-Pasangan (n -> n)")
		var opB string
		fmt.Scan(&opB)
		opB = strings.ToUpper(strings.TrimSpace(opB))

		subset := data[:opA]

		var label string
		var hitung bool = true
		switch opB {
		case "A":
			label = "Mutasi 1 -> n"
		case "B":
			label = "Mutasi n -> n"
		default:
			fmt.Println("Pilihan tidak dikenal, dilewati.")
			hitung = false
		}
		if !hitung {
			continue
		}

		fmt.Println("Menjalankan algoritma...")
		start := time.Now()

		var hasil float64
		if opB == "A" {
			hasil = cMutAll(subset)
		} else {
			hasil = cMutOneToAll(subset)
		}

		elapsed := time.Since(start)
		fmt.Printf("%s : %.6f\n", label, hasil)
		fmt.Printf("Waktu eksekusi algoritma: %s\n", elapsed)
		fmt.Printf("Dalam milidetik: %d ms\n", elapsed.Milliseconds())

		if !konfirmasi("Lanjut iterasi berikutnya?") {
			break
		}
	}
}
