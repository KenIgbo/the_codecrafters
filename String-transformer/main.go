package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Welcome to text formatter")
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\n>>> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println(err)
		}

		line1 := strings.Fields(line)
		line2 := strings.Join(line1, " ")
		if line2 == "" {
			continue
		}

		var word string
		var command string

		if strings.Contains(line2, " ") {
			d := strings.Index(line2, " ")
			command = line2[:d]
			word = line2[d+1:]
		} else {
			command = string(line2)
		}

		command = strings.ToLower(command)
		if command == "exit" {
			fmt.Println("Goodbye!")
			return
		}

		commands := []string{"upper", "lower", "cap", "title", "snake", "reverse"}
		for _, r := range commands {
			if command == r && word == "" {
				fmt.Printf("No text provided\nUsage: %s <text>", r)
			}
		}

		switch command {
		case "upper":
			upper(word)
		case "lower":
			lower(word)
		case "cap":
			cap(word)
		case "title":
			title(word)
		case "snake":
			snake(word)
		case "reverse":
			bigR(word)
		default:
			fmt.Printf("Unknown command \"%s\"\nValid commands: upper, lower, cap, title, snake, reverse, exit\n", command)
			continue
		}
	}
}

func upper(s string) {
	fmt.Println(strings.ToUpper(s))
}

func lower(s string) {
	fmt.Println(strings.ToLower(s))
}

func cap(s string) {
	if len(s)>0 {
		fmt.Println(strings.ToUpper(string(s[0])) + strings.ToLower(s[1:]))
	}
}

func snake(s string) {
	nS := ""
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r == ' ' || r == '_' {
			nS += string(r)
		}
	}

	for _, r := range nS {
		if r >= 'A' && r <= 'Z' {
			nS = strings.Replace(nS, string(r), strings.ToLower(string(r)), 1)
		}
	}


	finalStr := strings.Fields(nS)
	finalS := strings.Join(finalStr, "_")

	finalS= strings.Trim(finalS, "_")

	for strings.Contains(finalS, "__") {
		finalS = strings.ReplaceAll(finalS, "__", "_")
	}

	fmt.Println(finalS)
}

func title(s string) {
	smallWords := []string{"a", "an", "the", "and", "but", "or", "for", "nor", "on", "at", "to", "by", "in", "of", "up", "as", "is", "it"}
	sSlice := strings.Fields(s)
	for i := 0; i < len(sSlice); i++ {
		sSlice[i] = strings.ToUpper(sSlice[i][:1]) + strings.ToLower(sSlice[i][1:])
	}

	for i := 0; i < len(sSlice); i++ {
		for j := 0; j < len(smallWords); j++ {
			if strings.ToLower(sSlice[i]) == smallWords[j] && i != 0 {
				sSlice[i] = smallWords[j]
			}
		}
	}

	fmt.Println(strings.Join(sSlice, " "))
}

func smallR(s string) string {
	s1 := ""
	for i := len(s) - 1; i >= 0; i-- {
		s1 += string(s[i])
	}
	return s1
}
func bigR(s string) {
	sSlice := strings.Fields(s)

	for i := 0; i < len(sSlice); i++ {
		sSlice[i] = smallR(sSlice[i])
	}

	fmt.Println(strings.Join(sSlice, " "))
}
