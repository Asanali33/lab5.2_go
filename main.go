package main

import "fmt"

const N = 7

func main() {
	var rain [N]float64

	if err := Fill(&rain); err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	PrintReport(rain)

	var idx int
	fmt.Print("Введите индекс дня (0-6): ")
	fmt.Scan(&idx)

	value, err := GetByIndex(rain, idx)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	fmt.Printf("Осадки в день %d: %.2f мм\n", idx, value)
}
