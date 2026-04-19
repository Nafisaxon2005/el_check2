package main

import (
	"el_check/internal"
	"fmt"
)

func main() {
	var sName, sLastName, rName, rLastName string
	var cardNumber string
	var amount int
	var isAlif int

	fmt.Print("Имя отправителя: ")
	fmt.Scan(&sName)

	fmt.Print("Фамилия отправителя: ")
	fmt.Scan(&sLastName)

	fmt.Print("Имя получателя: ")
	fmt.Scan(&rName)

	fmt.Print("Фамилия получателя: ")
	fmt.Scan(&rLastName)

	fmt.Print("Номер карты получателя: ")
	fmt.Scan(&cardNumber)

	fmt.Print("Введите сумму: ")
	fmt.Scan(&amount)

	fmt.Print("Alif карта? (1-да/0-нет): ")
	fmt.Scan(&isAlif)

	sender := internal.FormatFullName(sName, sLastName)
	receiver := internal.FormatFullName(rName, rLastName)
	transID := internal.GenerateTransactionID()
	maskedCard := internal.MaskCard(cardNumber)
	currentTime := internal.GetCurrentTime()
	commission := internal.CalculateCommission(amount, isAlif == 1)
	totalSum := amount + commission

	internal.PrintReceipt(
		sender,
		receiver,
		maskedCard,
		currentTime,
		transID,
		amount,
		commission,
		totalSum,
	)
}
