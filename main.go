package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	games := []string{}
	reviews := []string{}

	for {
		fmt.Println("--- Меню Базы Отзывов Игр ---")
		fmt.Println("1. Добавить новую игру")
		fmt.Println("2. Показать список всех игр")
		fmt.Println("3. Добавить отзыв для игры")
		fmt.Println("4. Показать отзывы для конкретной игры")
		fmt.Println("5. Показать все отзывы")
		fmt.Println("6. Выход")
		fmt.Print("Выберите пункт меню: ")

		var choice string
		fmt.Scanln(&choice)

		if choice == "6" {
			fmt.Println("До свидания!")
			return
		}

		switch choice {
		case "1":
			fmt.Print("Название игры: ")
			title := readLine()
			fmt.Print("Жанр: ")
			genre := readLine()
			fmt.Print("Разработчик: ")
			dev := readLine()
			id := strconv.Itoa(len(games) + 1)
			games = append(games, id+";"+title+";"+genre+";"+dev)
			fmt.Printf("Игра '%s' добавлена с ID: %s\n", title, id)

		case "2":
			fmt.Println("--- Список всех игр ---")
			for _, g := range games {
				parts := strings.Split(g, ";")
				fmt.Printf("ID: %s, Название: %s, Жанр: %s, Разработчик: %s\n", parts[0], parts[1], parts[2], parts[3])
			}

		case "3":
			fmt.Println("--- Добавить отзыв ---")
			for _, g := range games {
				parts := strings.Split(g, ";")
				fmt.Printf("ID: %s, Название: %s, Жанр: %s, Разработчик: %s\n", parts[0], parts[1], parts[2], parts[3])
			}
			fmt.Print("Введите ID игры: ")
			gameID := readLine()

			found := false
			for _, g := range games {
				if strings.HasPrefix(g, gameID+";") {
					found = true
					break
				}
			}
			if !found {
				fmt.Println("Игра с таким ID не найдена.")
				continue
			}

			fmt.Print("Ваше имя: ")
			author := readLine()
			fmt.Print("Оценка (1-10): ")
			rating := readLine()
			fmt.Print("Текст отзыва: ")
			text := readLine()
			date := "2025-12-11"

			reviews = append(reviews, gameID+";"+author+";"+rating+";"+text+";"+date)
			fmt.Printf("Отзыв к игре '%s' добавлен.\n", getGameTitle(gameID, games))

		case "4":
			fmt.Println("--- Отзывы для конкретной игры ---")
			for _, g := range games {
				parts := strings.Split(g, ";")
				fmt.Printf("ID: %s, Название: %s, Жанр: %s, Разработчик: %s\n", parts[0], parts[1], parts[2], parts[3])
			}
			fmt.Print("Введите ID игры: ")
			gameID := readLine()

			found := false
			for _, g := range games {
				if strings.HasPrefix(g, gameID+";") {
					found = true
					break
				}
			}
			if !found {
				fmt.Println("Игра с таким ID не найдена.")
				continue
			}

			hasReviews := false
			for _, r := range reviews {
				parts := strings.Split(r, ";")
				if parts[0] == gameID {
					hasReviews = true
					fmt.Printf("Автор: %s, Оценка: %s/10, Дата: %s\n", parts[1], parts[2], parts[4])
					fmt.Printf("Текст: %s\n", parts[3])
					fmt.Println("---")
				}
			}
			if !hasReviews {
				fmt.Printf("Отзывов для этой игры пока нет.\n")
			}

		case "5":
			fmt.Println("--- Все отзывы ---")
			for _, r := range reviews {
				parts := strings.Split(r, ";")
				gameTitle := getGameTitle(parts[0], games)
				fmt.Printf("Игра: %s (ID: %s)\n", gameTitle, parts[0])
				fmt.Printf("Автор: %s, Оценка: %s/10, Дата: %s\n", parts[1], parts[2], parts[4])
				fmt.Printf("Текст: %s\n", parts[3])
				fmt.Println("---")
			}

		default:
			fmt.Println("Неверный выбор.")
		}
	}
}

func readLine() string {
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func getGameTitle(id string, games []string) string {
	for _, g := range games {
		if strings.HasPrefix(g, id+";") {
			parts := strings.Split(g, ";")
			return parts[1]
		}
	}
	return "Неизвестная игра"
}
