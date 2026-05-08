package main

import (
	"fmt"
	"math/rand"
)

/*
[TASK-002] Угадай число
1. привет
2. ввод юзера
3. проверка на победу
4. вывод ориентира "меньше-больше"
5. победа или цикл
*/
func main() {
	var guessedNum int = int(rand.Intn(10) + 1)
	var userNum int
	var counter int = 1

	fmt.Println("Добро пожаловать в игру \"Угадай число\"!")

	for {
		fmt.Println("Угадай число (1-10): ")
		fmt.Scan(&userNum)

		if userNum == guessedNum {
			fmt.Printf("Ура, победа! Число было: %d. %s\n", guessedNum, checkWin(counter))
			break
		}

		if userNum < guessedNum {
			fmt.Println("Больше!")
		} else {
			fmt.Println("Меньше!")
		}
		counter++
	}
}

func checkWin(attempts int) string {
	switch attempts {
	case 1:
		return "Гений!"
	case 2, 3:
		return "Неплохо"
	default:
		return "Мог бы и быстрее"
	}
}
