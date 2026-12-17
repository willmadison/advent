package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/fatih/color"
	"github.com/willmadison/advent/internal/problems"
)

func main() {
	year := time.Now().Year()

	if os.Getenv("YEAR") != "" {
		year, _ = strconv.Atoi(os.Getenv("YEAR"))
	}

	response, err := problems.Fetch(year, os.Getenv("DAY"), os.Getenv("SESSION_ID"))

	if err != nil {
		fmt.Printf("encountered an error fetching Day %s input: %v", os.Getenv("DAY"), err)
		os.Exit(1)
	}

	defer response.Close()

	key := os.Getenv("DAY")
	if part := os.Getenv("PART"); part != "" && part != "1" {
		key += "." + part
	}

	solve, ok := solvers[key]
	if !ok {
		fmt.Printf("no solver registered for %q in cmd/advent/solvers.go\n", key)
		os.Exit(1)
	}

	start := time.Now()

	answer, err := solve(response)
	if err != nil {
		fmt.Printf("encountered an error solving Day %s: %v\n", os.Getenv("DAY"), err)
		os.Exit(1)
	}

	color.Green("=================")
	color.Green("%v", answer)
	color.Green("=================")

	fmt.Println("solved in", time.Since(start))
}
