package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// Deklarasi slice
var data []string
var pil []string


// read fast in fast out flush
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

func sequenceBuf(a, b string, peq, dp []uint64) (float64, []uint64, []uint64) {
	// membandingkan 2 string yang bisa berbeda panjang (bit-parallel LCS, O(n * ceil(m/64)))
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return 0, peq, dp
	}
	if n == 0 || m == 0 {
		return 1, peq, dp
	}
	if a == b {
		return 0, peq, dp
	}

	mx := n
	if m > mx {
		mx = m
	}
	if n < m {
		a, b = b, a
		n, m = m, n
	}

	w := (m + 63) >> 6
	needPeq := 256 * w
	if cap(peq) < needPeq {
		peq = make([]uint64, needPeq)
	} else {
		peq = peq[:needPeq]
		clear(peq)
	}
	if cap(dp) < w {
		dp = make([]uint64, w)
	} else {
		dp = dp[:w]
		clear(dp)
	}

	for j := 0; j < m; j++ {
		peq[int(b[j])*w+(j>>6)] |= 1 << (uint(j) & 63)
	}
	for i := 0; i < n; i++ {
		off := int(a[i]) * w
		var shiftCarry uint64 = 1
		var subBorrow uint64 = 0
		for k := 0; k < w; k++ {
			x := dp[k] | peq[off+k]
			t := (dp[k] << 1) | shiftCarry
			shiftCarry = dp[k] >> 63
			diff, bOut := bits.Sub64(x, t, subBorrow)
			subBorrow = bOut
			dp[k] = x & ^diff
		}
	}

	lcs := 0
	for k := 0; k < w; k++ {
		lcs += bits.OnesCount64(dp[k])
	}
	return 1.0 - float64(lcs)/float64(mx), peq, dp
}


func cMutAll(s []string)float64{
// 1 -> n model || first is parent
return 0

}

func cMutOneToAll(s []string)float64{
// n -> n model || dominan is parent
return 0


}


func main() {
	// mulai mencatat waktu exekusi
	start := time.Now()
	var err error
	data, err = ReadTxtFile("data.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Data berhasil masuk dengan jumlah : ", len(data))
	fmt.Println("Isi data:", len(data))
	s := true
	var opA int
	var opB string
	for s != false{
		// pilihan
		fmt.Println("Masukan Banyak Data Operasi (Max ALL data) : ")
		fmt.Scan(&opA)
		fmt.Println("Pilih Proses : ")
		fmt.Println("A. Cek Tingkat Mutasi Keseluruhan")
		fmt.Println("B. Cek Tingkat Mutasi Pertama Terhadap Semua")
		fmt.Scan(&opB)
		pil = append(pil, data[:opA]...)
		if opB == 'A'{
			cMutAll(pil)
		}else if opB == 'B'{
			cMutOneToAll(pil)
		}

		// next
		if konfirmasi('test') {
		fmt.Println("Menjalankan algoritma...")
		} else {
			fmt.Println("Algoritma dibatalkan.")
		}

	}

	// akhiri pencatatan exekusi dan menampilkan
	elapsed := time.Since(start)
	fmt.Printf("Waktu eksekusi: %s\n", elapsed)
	// Atau jika ingin spesifik dalam milidetik / mikrodetik:
	fmt.Printf("Dalam milidetik: %d ms\n", elapsed.Milliseconds())
}
// next confirmation
func konfirmasi(pesan string) bool {
	var input string
	for {
		fmt.Printf("%s (y/n): ", pesan)
		fmt.Scan(&input)

		// Ubah ke huruf kecil semua agar input "Y" atau "N" tetap terbaca
		input = strings.ToLower(strings.TrimSpace(input))

		if input == "y" {
			return true
		} else if input == "n" {
			return false
		}

		// Jika input bukan y atau n, loop akan mengulang pertanyaan
		fmt.Println("Input tidak valid! Harap masukkan 'y' atau 'n'.")
	}
}
