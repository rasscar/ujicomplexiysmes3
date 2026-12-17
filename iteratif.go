package main

import (
	"bufio"
	"fmt"
	"io"
	"math/bits"
	"os"
	"strings"
	"time"
)

var data []string
var peqBuf []uint64
var dpBuf []uint64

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

func sequenceBuf(a, b string) float64 {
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
	if n < m {
		a, b = b, a
		n, m = m, n
	}
	mx := n

	w := (m + 63) >> 6
	needPeq := 256 * w
	if cap(peqBuf) < needPeq {
		peqBuf = make([]uint64, needPeq)
	} else {
		peqBuf = peqBuf[:needPeq]
		clear(peqBuf)
	}
	if cap(dpBuf) < w {
		dpBuf = make([]uint64, w)
	} else {
		dpBuf = dpBuf[:w]
		clear(dpBuf)
	}

	for j := 0; j < m; j++ {
		peqBuf[int(b[j])*w+(j>>6)] |= 1 << (uint(j) & 63)
	}
	for i := 0; i < n; i++ {
		off := int(a[i]) * w
		var shiftCarry uint64 = 1
		var subBorrow uint64 = 0
		for k := 0; k < w; k++ {
			x := dpBuf[k] | peqBuf[off+k]
			t := (dpBuf[k] << 1) | shiftCarry
			shiftCarry = dpBuf[k] >> 63
			diff, bOut := bits.Sub64(x, t, subBorrow)
			subBorrow = bOut
			dpBuf[k] = x & ^diff
		}
	}

	lcs := 0
	for k := 0; k < w; k++ {
		lcs += bits.OnesCount64(dpBuf[k])
	}
	return 1.0 - float64(lcs)/float64(mx)
}

func cMutAll(s []string) float64 {
	if len(s) < 2 {
		return 0
	}
	parent := s[0]
	total := 0.0
	for i := 1; i < len(s); i++ {
		total += sequenceBuf(parent, s[i])
	}
	return total / float64(len(s)-1)
}

func cMutOneToAll(s []string) float64 {
	if len(s) < 2 {
		return 0
	}
	total := 0.0
	count := 0
	for i := 0; i < len(s); i++ {
		for j := i + 1; j < len(s); j++ {
			total += sequenceBuf(s[i], s[j])
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return total / float64(count)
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

		var hasil float64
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
