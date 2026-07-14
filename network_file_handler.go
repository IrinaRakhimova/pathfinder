package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ParseFile(path string) ([]string, error) {
	return ReadFile(path)
}

func ReadFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open network map")
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading network map file")
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("network map file is empty")
	}
	return lines, nil
}
