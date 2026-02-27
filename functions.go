package main

import (
	"errors"
	"fmt"
)

func Fill(a *[N]float64) error {
	for i := range a {
		fmt.Printf("Осадки за день %d: ", i)
		if _, err := fmt.Scan(&a[i]); err != nil {
			return errors.New("ошибка ввода")
		}
		if a[i] < 0 {
			return errors.New("осадки не могут быть отрицательными")
		}
	}
	return nil
}

func GetByIndex(a [N]float64, idx int) (float64, error) {
	if idx < 0 || idx >= len(a) {
		return 0, errors.New("индекс вне диапазона")
	}
	return a[idx], nil
}

func CountAbove(a [N]float64, threshold float64) int {
	count := 0
	for _, v := range a {
		if v > threshold {
			count++
		}
	}
	return count
}

func PrintReport(a [N]float64) {
	fmt.Println("Дни с осадками больше 0:")
	for i, v := range a {
		if v > 0 {
			fmt.Printf("День %d: %.2f мм\n", i, v)
		}
	}
}
