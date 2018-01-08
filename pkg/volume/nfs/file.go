package nfs

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

// writeLines writes the lines to the given file.
func writeLines(lines []string, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	w := bufio.NewWriter(file)
	for _, line := range lines {
		fmt.Fprintln(w, line)
	}
	return w.Flush()
}

func removeString(slice []string, element int) ([]string, error) {
	if len(slice) <= element {
		return slice, fmt.Errorf("array index out of range")
	}
	slice = append(slice[:element], slice[element+1:]...)
	return slice, nil
}

func appendStringToFile(path, text string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, os.ModeAppend)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(text)
	if err != nil {
		return err
	}
	return nil
}

func removeStringFromFile(path, text string) error {
	lines, err := readLines(path)
	if err != nil {
		return err
	}
	for i, line := range lines {
		if strings.Contains(line, text) {
			lines, err = removeString(lines, i)
			if err != nil {
				return err
			}
			err = writeLines(lines, path)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
