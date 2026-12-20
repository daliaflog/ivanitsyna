package main

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Environment map[string]EnvValue

// EnvValue helps to distinguish between empty files and files with the first empty line.
type EnvValue struct {
	Value      string
	NeedRemove bool
}

// ReadDir reads a specified directory and returns map of env variables.
// Variables represented as files where filename is name of variable, file first line is a value.
func ReadDir(dir string) (Environment, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	env := make(Environment)

	for _, entry := range entries {
		name := entry.Name()

		if !entry.Type().IsRegular() || strings.Contains(name, "=") {
			continue
		}

		value, err := readValue(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}

		env[name] = value
	}

	return env, nil
}

// readValue отличает пустой файл от файла с пустой первой строкой.
func readValue(path string) (EnvValue, error) {
	file, err := os.Open(path)
	if err != nil {
		return EnvValue{}, err
	}

	defer file.Close()

	line, err := bufio.NewReader(file).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return EnvValue{}, err
	}

	if line == "" {
		return EnvValue{NeedRemove: true}, nil
	}

	line = strings.TrimRight(strings.TrimSuffix(line, "\n"), " \t\r")

	return EnvValue{Value: strings.ReplaceAll(line, "\x00", "\n")}, nil
}
