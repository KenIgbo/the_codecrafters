package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(">> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input")
		}

		line = strings.TrimSpace(line)
		parts := strings.Fields(line)

		if len(parts) == 0 {
			fmt.Println("type something")
			continue
		}

		command := strings.ToLower(parts[0])
		if command == "quit" {
			fmt.Println("Goodbye!")
			return
		}

		if len(parts) != 3 {
			fmt.Println("Error... usage: convert <number to convert> <base of number to convert>")
			continue
		}

		num := parts[1]
		base := parts[2]

		if command == "convert" && base == "hex" {
			hexTo10, err := strconv.ParseInt(num, 16, 64)
			if err != nil {
				fmt.Println("Error, one or more of your inputs is invalid")
				continue
			}
			fmt.Println("Decimal:", hexTo10)
			continue

		} else if command == "convert" && base == "bin" {
			binTo10, err := strconv.ParseInt(num, 2, 64)
			if err != nil {
				fmt.Println("Error, one or more of your inputs is invalid")
				continue
			}
			fmt.Println("Decimal:", binTo10)
			continue

		} else if command == "convert" && base == "dec" {
			numToInt64, err := strconv.ParseInt(num, 10, 64)
			if err != nil {
				fmt.Println("Error, one or more of your inputs is invalid")
				continue
			}
			numToBin := strconv.FormatInt(numToInt64, 2)
			fmt.Println("Binary:", numToBin)

			numToHex := strconv.FormatInt(numToInt64, 16)
			fmt.Println("Hex:", strings.ToUpper(numToHex))

		} else {
			fmt.Println("Error, one or more of your inputs is invalid")
		}
	}
}
