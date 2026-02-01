package main

import (
	"fmt"
	"github.com/dissipative/ribosome/cmd/ribosome/translate"
	"os"
	"runtime"
	"strconv"
)

func main() {
	cpus()

	if len(os.Args) < 2 {
		fmt.Println("Expected a subcommand")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "translate":
		translate.Run(os.Args[len(os.Args)-1])
	default:
		fmt.Printf("Unknown subcommand: %s\n", os.Args[1])
		os.Exit(1)
	}
}

func cpus() {
	gomaxprocsStr := os.Getenv("GOMAXPROCS")
	gomaxprocs, err := strconv.Atoi(gomaxprocsStr)

	if err != nil {
		gomaxprocs = runtime.NumCPU()
	}

	fmt.Printf("Number of logical processors used by current process: %d\n", gomaxprocs)
}
