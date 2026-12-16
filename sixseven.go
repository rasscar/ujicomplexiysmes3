package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func base2bit(b byte) int {
	if b == 'A' {
		return 0
	}
	if b == 'C' {
		return 1
	}
	if b == 'G' {
		return 2
	}
	if b == 'T' {
		return 3
	}
	return -1
}

func shift6(seq string) []uint64 {
	var out []uint64
	var cur uint64
	var n, i, v, nbit int
	n = len(seq)
	out = make([]uint64, 0)
	for i = 0; i < n; i++ {
		v = base2bit(seq[i])
		if v < 0 {
			cur = 0
			nbit = 0
			continue
		}
		cur = (cur << 2) | uint64(v)
		nbit += 2
		if nbit == 6 {
			out = append(out, cur&0x3F)
			cur = 0
			nbit = 0
		}
	}
	return out
}

func shift6Overlap(seq string) []uint64 {
	var out []uint64
	var cur uint64
	var n, i, v, valid int
	n = len(seq)
	out = make([]uint64, 0)
	for i = 0; i < n; i++ {
		v = base2bit(seq[i])
		if v < 0 {
			cur = 0
			valid = 0
			continue
		}
		cur = ((cur << 2) | uint64(v)) & 0x3F
		valid++
		if valid >= 3 {
			out = append(out, cur)
		}
	}
	return out
}

func hitungCocok6(a, b string, ovl bool) (int, int, int) {
	var ca, cb []uint64
	var i, jum, tA, tB int
	var sA, sB map[uint64]bool
	if ovl {
		ca = shift6Overlap(a)
		cb = shift6Overlap(b)
	} else {
		ca = shift6(a)
		cb = shift6(b)
	}
	tA = len(ca)
	tB = len(cb)
	jum = 0
	if tA == 0 || tB == 0 {
		return 0, tA, tB
	}
	sA = make(map[uint64]bool, tA)
	for i = 0; i < tA; i++ {
		sA[ca[i]] = true
	}
	sB = make(map[uint64]bool)
	for i = 0; i < tB; i++ {
		if sA[cb[i]] && !sB[cb[i]] {
			sB[cb[i]] = true
			jum++
		}
	}
	return jum, tA, tB
}

func jaccard6(a, b string, ovl bool) float64 {
	var ca, cb []uint64
	var i, jum, uni int
	var sA, sB map[uint64]bool
	if ovl {
		ca = shift6Overlap(a)
		cb = shift6Overlap(b)
	} else {
		ca = shift6(a)
		cb = shift6(b)
	}
	sA = make(map[uint64]bool, len(ca))
	for i = 0; i < len(ca); i++ {
		sA[ca[i]] = true
	}
	sB = make(map[uint64]bool, len(cb))
	for i = 0; i < len(cb); i++ {
		sB[cb[i]] = true
	}
	jum = 0
	for k := range sB {
		if sA[k] {
			jum++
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
	var i, mNo, tA, tB, mOv, oA, oB int
	var jNo, jOv float64

	if len(os.Args) >= 3 {
		seqs = append(seqs, bacaSeq(os.Args[1]), bacaSeq(os.Args[2]))
	} else {
		seqs = []string{
			"ATGAACGAAAATCTATTCGCTTCATTCGCTGCCCCCACAATCCTAGGCTTACCCGCCGCAGTACTAATCATTCTATTCCCCCCTCTACTGGTCCCCACTTCTAAACATCTCATCAACAACCGACTAATTACCACCCAACAATGACTAATTCAACTGACCTCAAAACAAATAATAACTATACACAGCACTAAAGGACGAACCTGATCTCTCATACTAGTATCCTTAATCATTTTTATTACCACAACCAATCTTCTTGGGCTTCTACCCCACTCATTCACACCAACCACCCAACTATCTATAAACCTAGCCATGGCTATCCCCCTATGAGCAGGCGCAGTAGTCATAGGCTTTCGCTTTAAGACTAAAAATGCCCTAGCCCACTTCTTACCGCAAGGCACACCTACACCCCTTATCCCCATACTAGTTATCATCGAAACTATTAGCCTACTCATTCAACCAATAGCCTTAGCCGTACGTCTAACCGCTAACATTACTGCAGGCCACCTACTCATGCACCTAATTGGAAGCGCCACACTAGCATTATCAACTATCAATCTACCCTATGCACTCATTATCTTCACAATTCTAATCCTACTGACTATTCTAGAGATCGCCGTCGCCTTAATCCAAGCCTACGTTTTTACACTTCTAGTGAGCCTCTACCTGCACGACAACACATAA",
			"ATGAACGAAAATCTATTCGCTTCATTCGCTGCCCCCACAATCCTAGGCTTACCCGCCGCAGTACTAATCATTCTATTCCCCCCTCTACTGGTCCCCACTTCTAAACATCTCATCAACAACCGACTAATTACCACCCAACAATGACTAATTCAACTGACCTCAAAACAAATAATAACTATACACAGCACTAAAGGACGAACCTGATCTCTCATACTAGTATCCTTAATCATTTTTATTACCACAACCAATCTTCTTGGGCTTCTACCCCACTCATTCACACCAACCACCCAACTATCTATAAACCTAGCCATGGCTATCCCCCTATGAGCAGGCGCAGTAGTCATAGGCTTTCGCTTTAAGACTAAAAATGCCCTAGCCCACTTCTTACCGCAAGGCACACCTACACCCCTTATCCCCATACTAGTTATCATCGAAACTATTAGCCTACTCATTCAACCAATAGCCTTAGCCGTACGTCTAACCGCTAACATTACTGCAGGCCACCTACTCATGCACCTAATTGGAAGCGCCACACTAGCATTATCAACTATCAATCTACCCTATGCACTCATTATCTTCACAATTCTAATCCTACTGACTATTCTAGAGATCGCCGTCGCCTTAATCCAAGCCTACGTTTTTACACTTCTAGTGAGCCTCTACCTGCACGACAACACATAATTTTTTTTTTTTTTTTTTTT",
		}
	}

	mNo, tA, tB = hitungCocok6(seqs[0], seqs[1], false)
	mOv, oA, oB = hitungCocok6(seqs[0], seqs[1], true)
	jNo = jaccard6(seqs[0], seqs[1], false)
	jOv = jaccard6(seqs[0], seqs[1], true)

	fmt.Println(mNo, tA, tB, jNo)
	fmt.Println(mOv, oA, oB, jOv)
}
