package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"

	"github.com/Bakarseck/file"
)

func main() {

	var numbers []float64

	start := 0
	end := 0

	reader := bufio.NewScanner(os.Stdin)

	for reader.Scan() {
		number, _ := strconv.Atoi(reader.Text())
		numbers = append(numbers, float64(number))

		if len(numbers) <= 10 {
			start = number + 100
			end = number + 100
		} else {
			average := file.Average(numbers)
			std := file.StandardDeviation(numbers, average)
			start = int(average) - int(math.Round(1.28*float64(std)))
			end = int(average) + int(math.Round(1.28*float64(std)))
		}
	}

	fmt.Printf("%d %d", start, end)

}
