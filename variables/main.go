package main

import "fmt"

// [TASK-001] Переменные
func main() {
	name := "Влад"
	var age = 23
	var balance float64 = 2000.99
	const pi = 3.1415

	fmt.Printf("Имя: %s, Возраст: %d, Баланс: %.2f, Пи: %.4f\n", name, age, balance, pi)
}
