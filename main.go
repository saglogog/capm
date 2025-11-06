package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	// https://groups.google.com/g/gonum-dev/c/KmUvoWRhZUs
	"gonum.org/v1/gonum/stat"
)

// returns a single column of numbers from a csv file
func floatReader(file string, recordColumn int) []float64 {

	// use os.ReadFile to load the file into memory
	// Be careful with the os.ReadFile because it reads the whole file into memory.
	b, err := os.ReadFile(file)
	if err != nil {
		log.Fatal(err)
	}

	// `b` contains everything your file has.
	// This writes it to the Standard Out.
	// os.Stdout.Write(b)

	// read from csv - we convert the byte input from the file to string
	// added reader r configuration to use ; instead of , for comma
	r := csv.NewReader(strings.NewReader(string(b)))
	r.Comma = ';'

	var indexSlice []float64

	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}

		// dataSlice = append(record)
		x, err := strconv.ParseFloat(record[recordColumn], 64)
		if err != nil {
			log.Fatal(err)
		}
		indexSlice = append(indexSlice, x)
		// fmt.Print(x)
		// fmt.Println(record)

	}

	return indexSlice
}

func main() {

	// // use os.ReadFile to load the file into memory
	// // Be careful with the os.ReadFile because it reads the whole file into memory.
	// b, err := os.ReadFile("project_data/index.csv")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// // `b` contains everything your file has.
	// // This writes it to the Standard Out.
	// // os.Stdout.Write(b)

	// // read from csv - we convert the byte input from the file to string
	// // added reader r configuration to use ; instead of , for comma
	// r := csv.NewReader(strings.NewReader(string(b)))
	// r.Comma = ';'

	// var indexSlice []float64

	// for {
	// 	record, err := r.Read()
	// 	if err == io.EOF {
	// 		break
	// 	}
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}

	// 	// dataSlice = append(record)
	// 	x, err := strconv.ParseFloat(record[1], 64)
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// 	indexSlice = append(indexSlice, x)
	// 	// fmt.Print(x)
	// 	// fmt.Println(record)

	// }

	// testing the gonum/stats package
	// see following tutorial for
	// https://www.gonum.org/post/intro_to_stats_with_gonum/
	// x := []float64{8, 2, -9, 15, 4}
	// variance := stat.Variance(x, nil)
	// fmt.Printf("The variance of the samples is %.4f\n", variance)

	indexSlice := floatReader("project_data/index.csv", 1)

	// if this is the **sample**, we calculate the following measures
	// 1. Variance
	indexVariance := stat.Variance(indexSlice, nil)
	fmt.Printf("The variance of the index data is %.4f\n", indexVariance)
	//2. Standard Deviation
	indexStDev := stat.StdDev(indexSlice, nil)
	fmt.Printf("The standard deviation of the index data is %.4f\n", indexStDev)

	var indexPerformanceSlice []float64

	for i, indexValue := range indexSlice {
		if i > 0 {
			indexPerformanceSlice = append(indexPerformanceSlice, 100*(math.Log(indexValue)-math.Log(indexSlice[i-1])))
		}
	}

	fmt.Println(indexPerformanceSlice)
	// var columnSlice []float32

	// get column from data slice
	// for i, row s:= range dataSlice {
	// 	columnSlice = append((columnSlice, float32(row[i]))
	// }

	// fmt.Print(columnSlice)

	// find basic statistical properties of data:
	// variance, stde

}
