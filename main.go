package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	// fmt.Println("fag")

	// use os.ReadFile to load the file into memory
	// Be careful with the os.ReadFile because it reads the whole file into memory.
	b, err := os.ReadFile("project_data/index.csv")
	if err != nil {
		log.Fatal(err)
	}

	// `b` contains everything your file has.
	// This writes it to the Standard Out.
	// os.Stdout.Write(b)

	r := csv.NewReader(strings.NewReader(string(b)))

	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(record)
	}
}
