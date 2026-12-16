package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func lcs1D(a, b string) int {
	var n, m, i, j, prev, tmp int
	var dp []int
	n = len(a)
	m = len(b)
	if n == 0 || m == 0 {
		return 0
	}
	if n < m {
		a, b = b, a
		n, m = m, n
	}
	dp = make([]int, m+1)
	for i = 0; i < n; i++ {
		prev = 0
		for j = 0; j < m; j++ {
			tmp = dp[j+1]
			if a[i] == b[j] {
				dp[j+1] = prev + 1
			} else if dp[j] > dp[j+1] {
				dp[j+1] = dp[j]
			}
			prev = tmp
		}
	}
	return dp[m]
}

func jaccardKmer(a, b string, k int) float64 {
	var na, nb, i, jum, uni int
	var sA, sB map[string]bool
	var km string
	na = len(a)
	nb = len(b)
	if na < k || nb < k || k <= 0 {
		return 0
	}
	sA = make(map[string]bool, na-k+1)
	for i = 0; i <= na-k; i++ {
		sA[a[i:i+k]] = true
	}
	sB = make(map[string]bool, nb-k+1)
	jum = 0
	for i = 0; i <= nb-k; i++ {
		km = b[i : i+k]
		if !sB[km] {
			sB[km] = true
			if sA[km] {
				jum++
			}
		}
	}
	uni = len(sA) + len(sB) - jum
	if uni == 0 {
		return 0
	}
	return float64(jum) / float64(uni)
}

func bacaSeq(path string) string {
	var f *os.File
	var err error
	var sc *bufio.Scanner
	var sb strings.Builder
	var line string
	f, err = os.Open(path)
	if err != nil {
		os.Exit(1)
	}
	defer f.Close()
	sc = bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line = strings.TrimSpace(sc.Text())
		if len(line) == 0 || line[0] == '>' {
			continue
		}
		sb.WriteString(strings.ToUpper(line))
	}
	return sb.String()
}

func main() {
	var seqs []string
	var i, lcs, mks int
	var sim, mutMax, jacc float64

	if len(os.Args) >= 3 {
		seqs = append(seqs, bacaSeq(os.Args[1]), bacaSeq(os.Args[2]))
	} else {
		seqs = []string{
			"ATGAACGAAAATCTATTCGCTTCATTCGCTGCCCCCACAATCCTAGGCTTACCCGCCGCAGTACTAATCATTCTATTCCCCCCTCTACTGGTCCCCACTTCTAAACATCTCATCAACAACCGACTAATTACCACCCAACAATGACTAATTCAACTGACCTCAAAACAAATAATAACTATACACAGCACTAAAGGACGAACCTGATCTCTCATACTAGTATCCTTAATCATTTTTATTACCACAACCAATCTTCTTGGGCTTCTACCCCACTCATTCACACCAACCACCCAACTATCTATAAACCTAGCCATGGCTATCCCCCTATGAGCAGGCGCAGTAGTCATAGGCTTTCGCTTTAAGACTAAAAATGCCCTAGCCCACTTCTTACCGCAAGGCACACCTACACCCCTTATCCCCATACTAGTTATCATCGAAACTATTAGCCTACTCATTCAACCAATAGCCTTAGCCGTACGTCTAACCGCTAACATTACTGCAGGCCACCTACTCATGCACCTAATTGGAAGCGCCACACTAGCATTATCAACTATCAATCTACCCTATGCACTCATTATCTTCACAATTCTAATCCTACTGACTATTCTAGAGATCGCCGTCGCCTTAATCCAAGCCTACGTTTTTACACTTCTAGTGAGCCTCTACCTGCACGACAACACATAA",
			"ATGAACGAAAATCTATTCGCTTCATTCGCTGCCCCCACAATCCTAGGCTTACCCGCCGCAGTACTAATCATTCTATTCCCCCCTCTACTGGTCCCCACTTCTAAACATCTCATCAACAACCGACTAATTACCACCCAACAATGACTAATTCAACTGACCTCAAAACAAATAATAACTATACACAGCACTAAAGGACGAACCTGATCTCTCATACTAGTATCCTTAATCATTTTTATTACCACAACCAATCTTCTTGGGCTTCTACCCCACTCATTCACACCAACCACCCAACTATCTATAAACCTAGCCATGGCTATCCCCCTATGAGCAGGCGCAGTAGTCATAGGCTTTCGCTTTAAGACTAAAAATGCCCTAGCCCACTTCTTACCGCAAGGCACACCTACACCCCTTATCCCCATACTAGTTATCATCGAAACTATTAGCCTACTCATTCAACCAATAGCCTTAGCCGTACGTCTAACCGCTAACATTACTGCAGGCCACCTACTCATGCACCTAATTGGAAGCGCCACACTAGCATTATCAACTATCAATCTACCCTATGCACTCATTATCTTCACAATTCTAATCCTACTGACTATTCTAGAGATCGCCGTCGCCTTAATCCAAGCCTACGTTTTTACACTTCTAGTGAGCCTCTACCTGCACGACAACACATAATTTTTTTTTTTTTTTTTTTT",
		}
	}

	for i = 0; i < len(seqs); i++ {
		lcs = lcs1D(seqs[0], seqs[i])
		mks = len(seqs[0])
		if len(seqs[i]) > mks {
			mks = len(seqs[i])
		}
		sim = 0
		if mks > 0 {
			sim = float64(lcs) / float64(mks)
		}
		mutMax = 1 - sim
		jacc = jaccardKmer(seqs[0], seqs[i], 6)
		fmt.Println(lcs, mutMax, jacc)
	}
}
