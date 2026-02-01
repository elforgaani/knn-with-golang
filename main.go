package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strconv"
)

type DataPoint struct {
	SepalLength float64
	SepalWidth  float64
	PetalLength float64
	PetalWidth  float64
	Class       string
}

type Neighbor struct {
	Distance float64
	Class    string
}

// Readting Dataset function
func ReadDataset(filepath string) [][]string {
	file, err := os.Open(filepath)
	if err != nil {
		log.Fatal("Could not open the csv file.")
	}
	reader := csv.NewReader(file)

	recordes, err := reader.ReadAll()
	if err != nil {
		log.Fatal("Could not read data from dataset.")
	}
	return recordes
}

// Parse String to Float Number
func ParseFloatNumber(number string) (value float64) {
	value, _ = strconv.ParseFloat(number, 64)
	return
}

func ManhattanDistance(x1, y1, w1, z1, x2, y2, w2, z2 float64) float64 {
	return math.Abs(x1-x2) + math.Abs(y1-y2) + math.Abs(w1-w2) + math.Abs(z1+z2)
}

// Heart of the KNN

func KNN(k int, dataset [][]string, newPoint DataPoint) string {
	var neighbors []Neighbor
	for _, value := range dataset {
		sepalLength := ParseFloatNumber(value[0])
		sepalWidth := ParseFloatNumber(value[1])
		petalLength := ParseFloatNumber(value[2])
		petalWidth := ParseFloatNumber(value[3])

		datapoint := DataPoint{
			sepalLength, sepalWidth, petalLength, petalWidth, value[4],
		}
		distance := ManhattanDistance(datapoint.SepalLength, datapoint.SepalWidth, datapoint.PetalLength, datapoint.PetalWidth, newPoint.SepalLength, newPoint.SepalWidth, newPoint.PetalLength, newPoint.PetalWidth)
		// irisFlowers = append(irisFlowers, datapoint)
		neighbors = append(neighbors, Neighbor{distance, value[4]})
	}
	// Order the dataset
	sort.Slice(neighbors, func(i, j int) bool {
		return neighbors[i].Distance < neighbors[j].Distance
	})

	votes := make(map[string]int)
	for i := range k {

		label := neighbors[i].Class
		votes[label]++
	}

	// Find label with most votes
	prediction := ""
	maxCount := 0
	for label, count := range votes {
		if count > maxCount {
			maxCount = count
			prediction = label
		}
	}

	return prediction
}

func main() {
	dataset := ReadDataset(
		"iris.csv")

	testPoint := DataPoint{
		SepalLength: 6.0,
		SepalWidth:  2.2,
		PetalLength: 4.0,
		PetalWidth:  1.0,
		Class:       "",
	}
	fmt.Println(KNN(5, dataset, testPoint))
}
