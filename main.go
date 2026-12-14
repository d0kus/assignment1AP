package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/d0kus/assignment1/company"
	"github.com/d0kus/assignment1/library"
	"github.com/d0kus/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()

	for {
		fmt.Println("=== MENU === ")
		fmt.Println("1) Library  2) Shapes  3) Company  4) Bank  0) Exit")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())
		switch choice {
		case "1":
			lib.Run(scanner)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			fmt.Println("Not implemented yet")
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}

	}
}
