package internal

import "fmt"

func PrintReceipt(sender, receiver, card, dateTime string, transID int,
	amount, commission, total int) {
	fmt.Println("\n========= Электронный чек =========")

	fmt.Printf("%-20s %s\n", "Отправитель:", sender)
	fmt.Printf("%-20s %s\n", "Получатель:", receiver)
	fmt.Printf("%-20s %d\n", "Номер транзакции:", transID)
	fmt.Printf("%-20s %s\n", "Счёт зачисления:", card)
	fmt.Printf("%-20s %s\n", "Дата и время:", dateTime)

	fmt.Printf("%-20s %d сум\n", "Сумма:", amount)
	fmt.Printf("%-20s %d сум\n", "Комиссия:", commission)
	fmt.Printf("%-20s %d сум\n", "Итого:", total)

	fmt.Println("AO ALIF TECH · Лицензия ЦБ РУз № 000010")
	fmt.Printf("%-20s %s\n", "Статус:", "Исполнено")
	fmt.Println("===================================")
}
