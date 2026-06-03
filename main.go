package main

import (
	"bufio"
	"fmt"
	"io/ioutil"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Использование: go run program.go <входной_файл> <выходной_файл>")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := ioutil.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Ошибка чтения файла с входными данными %v\n", err)
		os.Exit(1)
	}

	regex := regexp.MustCompile(`^\s*(-?\d+)\s*([\+\/\\\-\*])\s*(-?\d+)\s*=\?\s*$`)

	file, err := os.OpenFile(outputFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Printf("Ошибка чтения выходного файла: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	lines := strings.Split(string(data), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if matches := regex.FindStringSubmatch(line); matches != nil {
			left, _ := strconv.Atoi(matches[1])
			op := matches[2]
			right, _ := strconv.Atoi(matches[3])

			var result int
			switch op {
			case "+":
				result = left + right
			case "-":
				result = left - right
			case "*":
				result = left * right
			case "/":
				if right == 0 {
					continue
				}
				result = left / right
			}

			outputLine := fmt.Sprintf("%d%s%d=%d\n", left, op, right, result)
			writer.WriteString(outputLine)
		}
	}

	fmt.Printf("Результат сохранён в %s\n", outputFile)
}
