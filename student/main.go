package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

/*func main() {

	var numbers []float64

	start := 0
	end := 0

	reader := bufio.NewScanner(os.Stdin)

	for reader.Scan() {
		number, _ := strconv.Atoi(reader.Text())
		numbers = append(numbers, float64(number))

		if len(numbers) <= 10 {
			start = number - 100
			end = number + 100
		} else {
			average := Average(numbers)
			std := StandardDeviation(numbers, average)
			start = int(math.Round(average) - (math.Round(1.28*std)))
			end = int(average) + int(math.Round(1.28*std))
		}
	}

	fmt.Printf("%d %d", start, end)

}*/

func main() {
	var numbers []float64
	debut := 0
	fin := 0
	reader := bufio.NewScanner(os.Stdin)
	for reader.Scan() {
		nbr, _ := strconv.Atoi(reader.Text())
		numbers = append(numbers, float64(nbr))
		if len(numbers) <= 10 {
			debut = int(nbr) - 100
			fin = int(nbr) + 100
		} else {
			average := Average(numbers)
			std := StandardDeviation(numbers, average)
			debut = int(math.Round(average - 1.28*std))
			fin = int(math.Round(average + 1.28*std))
		}
		fmt.Printf("%d %d\n", debut, fin)
	}
}

func Variance(tabFloat []float64, mean float64) int {
	sum := 0.0
	for _, v := range tabFloat {
		sum += math.Pow(v-mean, 2)
	}
	return int(math.Round(sum / float64(len(tabFloat))))
}

/*****************Standard Deviation********************/
func StandardDeviation(tabFloat []float64, mean float64) float64 {
	return math.Sqrt(float64(Variance(tabFloat, mean)))
}

func Average(tabFloat []float64) float64 {
	sum := 0.0
	for _, v := range tabFloat {
		sum += v
	}
	return sum / float64(len(tabFloat))
}
