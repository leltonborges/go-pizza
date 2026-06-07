package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

func guessNumber() {
	fmt.Println("Guess Number")
	maxNumber := 1000
	rand.Seed(time.Now().UnixNano())
	secretNumber := rand.Intn(maxNumber) + 1
	fmt.Printf("Secret number: %d\n", secretNumber)
	var shoot int
	numberAttempts := 1
	for {
		fmt.Printf("Choose number between 1 and #%d:\n", maxNumber)
		var input string
		fmt.Scanln(&input)
		shoot, _ = strconv.Atoi(input)

		if shoot == secretNumber {
			break
		} else {
			if shoot > secretNumber {
				fmt.Printf("You have to choose a number less than #%d.\n", shoot)
			} else {
				fmt.Printf("You have to choose a number great than #%d.\n", shoot)
			}
			numberAttempts++
		}
	}

	palavraTentativa := "tentativa"
	if numberAttempts > 1 {
		palavraTentativa = "tentativas"
	}
	fmt.Printf("Isso aí! Você descobriu o número secreto %d com %d %s.\n", secretNumber, numberAttempts, palavraTentativa)
}
