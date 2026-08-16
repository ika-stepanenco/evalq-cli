package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type Case struct {
	Name    string
	Command string
}

func parseCasesFile(path string) ([]Case, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return parseCases(f)
}

func parseCases(r io.Reader) ([]Case, error) {
	scanner := bufio.NewScanner(r)
	var cases []Case
	current := -1
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.TrimSpace(line[1 : len(line)-1])
			if name == "" {
				return nil, errors.New("empty case section")
			}
			cases = append(cases, Case{Name: name})
			current = len(cases) - 1
			continue
		}
		if current == -1 {
			return nil, fmt.Errorf("key outside section: %q", line)
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("expected key=value: %q", line)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "command":
			cases[current].Command = value
		case "name":
			if value != "" {
				cases[current].Name = value
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(cases) == 0 {
		return nil, errors.New("no cases found")
	}
	return cases, nil
}
