package main

import (
	"bufio"
	"io"
	"os"
	"strings"
)

// ReadTxtFile membaca seluruh baris dari file .txt menggunakan bufio.NewReader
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
