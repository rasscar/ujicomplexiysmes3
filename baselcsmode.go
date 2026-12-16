package main

import (
	"fmt"
)

// LCS menghitung panjang dan mengembalikan string hasil Longest Common Subsequence
func LCS(s1, s2 string) (int, string) {
	// Konversi ke slice rune agar aman untuk karakter Unicode/multi-byte
	r1 := []rune(s1)
	r2 := []rune(s2)
	m, n := len(r1), len(r2)

	// Inisialisasi tabel DP berukuran (m+1) x (n+1)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	// Mengisi tabel DP (Bottom-Up)
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if r1[i-1] == r2[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else {
				if dp[i-1][j] > dp[i][j-1] {
					dp[i][j] = dp[i-1][j]
				} else {
					dp[i][j] = dp[i][j-1]
				}
			}
		}
	}

	// Backtracking dari kanan bawah ke kiri atas untuk merekonstruksi urutan LCS
	length := dp[m][n]
	lcsRunes := make([]rune, length)
	i, j, idx := m, n, length-1

	for i > 0 && j > 0 {
		if r1[i-1] == r2[j-1] {
			lcsRunes[idx] = r1[i-1]
			i--
			j--
			idx--
		} else if dp[i-1][j] > dp[i][j-1] {
			i--
		} else {
			j--
		}
	}

	return length, string(lcsRunes)
}

func main() {
	s1 := "ABCBDAB"
	s2 := "BDCABA"

	length, subseq := LCS(s1, s2)
	fmt.Printf("Panjang LCS: %d\n", length)     // Output: 4
	fmt.Printf("Subsequence: %s\n", subseq)    // Output: BCBA (atau BDAB)
}
