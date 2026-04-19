package internal

import (
	"math/rand"
	"strings"
	"time"
)

func MaskCard(cardNumber string) string {
	var lastfour string

	for i := len(cardNumber) - 4; i < len(cardNumber); i++ {
		lastfour = lastfour + string(cardNumber[i])
	}
	return "UZCARD**" + lastfour
}

func GenerateTransactionID() int {
	rand.Seed(time.Now().UnixNano())
	return rand.Intn(900000000) + 100000000
}

func GetCurrentTime() string {
	return time.Now().Format("2006.01.02 15:04")
}

func FormatFullName(firstName, lastName string) string {
	full := lastName + " " + firstName
	return strings.ToUpper(full)
}

func CalculateCommission(amount int, isAlif bool) int {
	if isAlif {
		return 0
	}

	return amount * 29 / 10000
}
