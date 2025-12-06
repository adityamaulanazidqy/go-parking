package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ReadCommandsFromFile(filename string) (
	[]string,
	error,
) {
	file, err := os.Open(fmt.Sprintf("./input/%s", filename))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var commands []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			commands = append(commands, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return commands, nil
}
