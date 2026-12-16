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

// ============================================================================
// 1. ALGORITMA ITERATIF (Bit-Parallel LCS + Loop Iteratif)
// ============================================================================

func sequenceBuf(a, b string, peq, dp []uint64) (float64, []uint64, []uint64) {
	// Membandingkan 2 string secara iteratif (bit-parallel LCS, O(n * ceil(m/64)))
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

// cMutAllIteratif membandingkan seluruh pasangan data (n -> n model) secara iteratif
func cMutAllIteratif(s []string) float64 {
	n := len(s)
	if n < 2 {
		return 0
	}

	var totalMutasi float64
	var jumlahPasangan int
	var peq, dp []uint64

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			var dist float64
			dist, peq, dp = sequenceBuf(s[i], s[j], peq, dp)
			totalMutasi += dist
			jumlahPasangan++
		}
	}

	return totalMutasi / float64(jumlahPasangan)
}

// cMutOneToAllIteratif membandingkan data pertama terhadap semua (1 -> n model) secara iteratif
func cMutOneToAllIteratif(s []string) float64 {
	n := len(s)
	if n < 2 {
		return 0
	}

	var totalMutasi float64
	var peq, dp []uint64
	parent := s[0]

	for i := 1; i < n; i++ {
		var dist float64
		dist, peq, dp = sequenceBuf(parent, s[i], peq, dp)
		totalMutasi += dist
	}

	return totalMutasi / float64(n-1)
}

// ============================================================================
// 2. ALGORITMA REKURSIF (Recursive LCS + Traversal Rekursif)
// ============================================================================

// lcsRekursifMurni menghitung panjang LCS dengan rekursi murni O(2^(n+m))
func lcsRekursifMurni(a, b string, i, j int) int {
	if i == 0 || j == 0 {
		return 0
	}
	if a[i-1] == b[j-1] {
		return 1 + lcsRekursifMurni(a, b, i-1, j-1)
	}
	atas := lcsRekursifMurni(a, b, i-1, j)
	kiri := lcsRekursifMurni(a, b, i, j-1)
	if atas > kiri {
		return atas
	}
	return kiri
}

// lcsRekursifMemo menghitung panjang LCS secara rekursif dengan tabel memo O(n*m)
func lcsRekursifMemo(a, b string, i, j int, memo [][]int) int {
	if i == 0 || j == 0 {
		return 0
	}
	if memo[i][j] != -1 {
		return memo[i][j]
	}
	if a[i-1] == b[j-1] {
		memo[i][j] = 1 + lcsRekursifMemo(a, b, i-1, j-1, memo)
		return memo[i][j]
	}
	atas := lcsRekursifMemo(a, b, i-1, j, memo)
	kiri := lcsRekursifMemo(a, b, i, j-1, memo)
	if atas > kiri {
		memo[i][j] = atas
	} else {
		memo[i][j] = kiri
	}
	return memo[i][j]
}

// sequenceRekursif menghitung jarak mutasi 2 string secara rekursif
func sequenceRekursif(a, b string) float64 {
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

	var lcs int
	// Rekursi murni untuk string pendek (<= 16 karakter), memoization jika lebih panjang
	if mx <= 16 {
		lcs = lcsRekursifMurni(a, b, n, m)
	} else {
		memo := make([][]int, n+1)
		for i := range memo {
			memo[i] = make([]int, m+1)
			for j := range memo[i] {
				memo[i][j] = -1
			}
		}
		lcs = lcsRekursifMemo(a, b, n, m, memo)
	}

	return 1.0 - float64(lcs)/float64(mx)
}

// cMutAllRekursif membandingkan seluruh pasangan data (n -> n model) secara rekursif
func cMutAllRekursif(s []string) float64 {
	n := len(s)
	if n < 2 {
		return 0
	}
	totalMutasi, jumlahPasangan := hitungPasanganRekursif(s, 0, 1)
	return totalMutasi / float64(jumlahPasangan)
}

func hitungPasanganRekursif(s []string, i, j int) (float64, int) {
	n := len(s)
	if i >= n-1 {
		return 0, 0
	}
	if j >= n {
		return hitungPasanganRekursif(s, i+1, i+2)
	}

	dist := sequenceRekursif(s[i], s[j])
	sisaMutasi, sisaPasangan := hitungPasanganRekursif(s, i, j+1)
	return dist + sisaMutasi, 1 + sisaPasangan
}

// cMutOneToAllRekursif membandingkan data pertama terhadap semua (1 -> n model) secara rekursif
func cMutOneToAllRekursif(s []string) float64 {
	n := len(s)
	if n < 2 {
		return 0
	}
	totalMutasi := hitungSatuKeSemuaRekursif(s[0], s, 1)
	return totalMutasi / float64(n-1)
}

func hitungSatuKeSemuaRekursif(parent string, s []string, idx int) float64 {
	if idx >= len(s) {
		return 0
	}
	return sequenceRekursif(parent, s[idx]) + hitungSatuKeSemuaRekursif(parent, s, idx+1)
}

// ============================================================================
// MAIN PROGRAM & BENCHMARK PERBANDINGAN
// ============================================================================

func main() {
	var err error
	data, err = ReadTxtFile("data.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Data berhasil masuk dengan jumlah :", len(data))

	s := true
	var opA int
	var opB string

	for s {
		fmt.Printf("\nMasukan Banyak Data Operasi (1 - %d) : ", len(data))
		fmt.Scan(&opA)

		if opA < 2 || opA > len(data) {
			fmt.Printf("Jumlah data harus antara 2 sampai %d!\n", len(data))
			continue
		}

		fmt.Println("Pilih Proses : ")
		fmt.Println("A. Cek Tingkat Mutasi Keseluruhan (n -> n)")
		fmt.Println("B. Cek Tingkat Mutasi Pertama Terhadap Semua (1 -> n)")
		fmt.Print("Pilihan (A/B): ")
		fmt.Scan(&opB)

		opB = strings.ToUpper(strings.TrimSpace(opB))
		pil = make([]string, opA)
		copy(pil, data[:opA])

		var hasilIter, hasilRek float64
		var durasiIter, durasiRek time.Duration

		if opB == "A" {
			fmt.Println("\nMenjalankan Cek Tingkat Mutasi Keseluruhan...")

			startIter := time.Now()
			hasilIter = cMutAllIteratif(pil)
			durasiIter = time.Since(startIter)

			startRek := time.Now()
			hasilRek = cMutAllRekursif(pil)
			durasiRek = time.Since(startRek)

		} else if opB == "B" {
			fmt.Println("\nMenjalankan Cek Tingkat Mutasi Pertama Terhadap Semua...")

			startIter := time.Now()
			hasilIter = cMutOneToAllIteratif(pil)
			durasiIter = time.Since(startIter)

			startRek := time.Now()
			hasilRek = cMutOneToAllRekursif(pil)
			durasiRek = time.Since(startRek)

		} else {
			fmt.Println("Pilihan tidak valid! Silakan pilih A atau B.")
			continue
		}

		// Tampilkan hasil perbandingan
		fmt.Println("\n================ HASIL PERBANDINGAN ================")
		fmt.Printf("[ITERATIF] Tingkat Mutasi : %.4f | Waktu: %s (%d µs / %d ms)\n",
			hasilIter, durasiIter, durasiIter.Microseconds(), durasiIter.Milliseconds())
		fmt.Printf("[REKURSIF] Tingkat Mutasi : %.4f | Waktu: %s (%d µs / %d ms)\n",
			hasilRek, durasiRek, durasiRek.Microseconds(), durasiRek.Milliseconds())
		fmt.Println("====================================================")

		if !konfirmasi("Apakah ingin melakukan pengujian lagi?") {
			s = false
			fmt.Println("Program selesai.")
		}
	}
}

// next confirmation
func konfirmasi(pesan string) bool {
	var input string
	for {
		fmt.Printf("%s (y/n): ", pesan)
		fmt.Scan(&input)

		input = strings.ToLower(strings.TrimSpace(input))

		if input == "y" {
			return true
		} else if input == "n" {
			return false
		}

		fmt.Println("Input tidak valid! Harap masukkan 'y' atau 'n'.")
	}
}
