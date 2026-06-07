package data

import (
	"encoding/json"
	"fmt"
	"os"
	"pizzaria/internal/models"
)

const pizzaFile = "dados/pizza.json"

var counterPizza = 1
var counterReview = 1
var Pizzas []models.Pizza

func SavePizza() {
	file, err := os.Create(pizzaFile)
	if err != nil {
		fmt.Println("Error file: ", err)
		return
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			fmt.Println("Error file: ", err)
		}
	}(file)

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(Pizzas); err != nil {
		fmt.Println("Error file: ", err)
		return
	}
}

func LoadPizzas() {
	file, err := os.Open(pizzaFile)
	if err != nil {
		if os.IsNotExist(err) {
			Pizzas = []models.Pizza{}
			return
		}
		fmt.Println("Error file: ", err)
		return
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			fmt.Println("Error file: ", err)
		}
	}(file)

	stat, err := file.Stat()

	if err != nil || stat.Size() == 0 {
		Pizzas = []models.Pizza{}
		return
	}

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&Pizzas); err != nil {
		fmt.Println("Error file: ", err)
		Pizzas = []models.Pizza{}
	}

	for _, pizza := range Pizzas {
		if pizza.ID >= counterPizza {
			counterPizza = pizza.ID + 1
		}

		for _, review := range pizza.Review {
			if review.ID >= counterReview {
				counterReview = review.ID + 1
			}
		}
	}
}

func GetIncrementPizza() int {
	counter := counterPizza
	counterPizza++
	return counter
}

func GetIncrementReview() int {
	qtd := counterReview
	counterReview++
	return qtd
}
