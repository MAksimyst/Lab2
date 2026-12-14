package main

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/nburate"
)

func category(value float64) string {
	if value < 50 {

	}
	if value <= 29.99 {
		return "Low"
	}
	if value < 40 {
		return "Moderate"
	}
	if value < 55 {
		return "High"
	}
	return "Very high"
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter count (5-100): ")
	text, _ := reader.ReadString('\n')
	count, err := strconv.Atoi(strings.TrimSpace(text))

	if err != nil || count < 5 || count > 100 {
		fmt.Println("Wrong count!")
		return
	}

	fmt.Print("Enter currency: ")
	currency, _ := reader.ReadString('\n')
	currency = strings.TrimSpace(currency)

	if currency == "" {
		fmt.Println("Currency cannot be empty!")
		return
	}

	currency = strings.ToUpper(currency)

	values, err := nburate.Generate(count, currency)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("\nCurrency:", currency)

	for i, value := range values {
		fmt.Printf("%d) %.2f UAH\n", i+1, value)
	}

	min := values[0]
	max := values[0]
	sum := 0.0

	low := 0
	moderate := 0
	high := 0
	veryHigh := 0
	kuchno := 0
	rangeOK := true

	for _, value := range values {
		sum += value

		if value < 8 {
			fmt.Println("Кучно")
			kuchno++
		}

		if value < min {
			min = value
		}

		if value > max {
			max = value
		}

		if value < 20 || value > 80 {
			rangeOK = false
		}

		switch category(value) {
		case "Кучно":
			kuchno++
		case "Low":
			low++
		case "Moderate":
			moderate++
		case "High":
			high++
		case "Very high":
			veryHigh++
		}
	}

	avg := sum / float64(len(values))

	fmt.Println("\n--- RESULTS ---")
	fmt.Printf("Sum: %.2f\n", sum)
	fmt.Printf("Minimum: %.2f\n", min)
	fmt.Printf("Maximum: %.2f\n", max)
	fmt.Printf("Average: %.2f\n", avg)

	fmt.Println("\n--- CATEGORIES ---")
	fmt.Println("Кучно:", kuchno)
	fmt.Println("Low:", low)
	fmt.Println("Moderate:", moderate)
	fmt.Println("High:", high)
	fmt.Println("Very high:", veryHigh)

	fmt.Println("\n--- RANGE CHECK ---")
	fmt.Println("PASSED:", rangeOK)

	fmt.Println("\n--- REPEATS: LOOPS ---")

	found := false

	for i := 0; i < len(values); i++ {
		already := false

		for j := 0; j < i; j++ {
			if values[i] == values[j] {
				already = true
			}
		}

		if !already {
			n := 0

			for j := 0; j < len(values); j++ {
				if values[i] == values[j] {
					n++
				}
			}

			if n > 1 {
				fmt.Printf("%.2f - %d times\n", values[i], n)
				found = true
			}
		}
	}

	if !found {
		fmt.Println("No repeats")
	}

	fmt.Println("\n--- REPEATS: MAP ---")

	m := make(map[float64]int)

	for _, value := range values {
		m[value]++
	}

	found = false

	for value, n := range m {
		if n > 1 {
			fmt.Printf("%.2f - %d times\n", value, n)
			found = true
		}
	}

	if !found {
		fmt.Println("No repeats")
	}

	fmt.Println("\n--- SEED CHECK ---")

	a, e1 := nburate.GenerateWithSeed(count, currency, 42)
	b, e2 := nburate.GenerateWithSeed(count, currency, 42)
	c, e3 := nburate.GenerateWithSeed(count, currency, 43)

	if e1 != nil || e2 != nil || e3 != nil {
		fmt.Println("Seed check: ERROR")
	} else {
		fmt.Println("Same seed:", reflect.DeepEqual(a, b))
		fmt.Println("Different seed:", !reflect.DeepEqual(a, c))
	}

	fmt.Println("\n--- EMPTY CURRENCY ---")

	_, err = nburate.Generate(5, "")

	if err != nil {
		fmt.Println("PASSED")
	} else {
		fmt.Println("FAILED")
	}

	fmt.Println("\n--- BOUNDARY CHECK ---")

	test := []float64{7, 29.99, 30, 39.99, 40, 54.99, 55}

	for _, value := range test {
		fmt.Printf("%.2f - %s\n", value, category(value))
	}

	fmt.Println("\n--- MANUAL EXAMPLE ---")

	example := []float64{25, 30, 40, 55, 60}

	sum = 0
	min = example[0]
	max = example[0]

	for _, value := range example {
		sum += value

		if value < min {
			min = value
		}

		if value > max {
			max = value
		}
	}

	fmt.Printf("Sum: %.2f\n", sum)
	fmt.Printf("Average: %.2f\n", sum/float64(len(example)))
	fmt.Printf("Minimum: %.2f\n", min)
	fmt.Printf("Maximum: %.2f\n", max)

	fmt.Println("\nProgram finished!")
}
