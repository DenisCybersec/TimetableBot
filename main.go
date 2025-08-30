package main

import (
	"fmt"
	"strconv"
	"strings"

	parser "github.com/DenisCybersec/TimetableBot/parser"
	tg_bot "github.com/DenisCybersec/TimetableBot/tg_bot"
)

func main() {
	pars := parser.NewParser("123")
	fmt.Println(pars.Name)
	Instutitions := pars.ParseInstitutionPage("https://rut-miit.ru/timetable")
	for _, value := range Instutitions {
		fmt.Println(value.Name)
		cources := value.Coursec
		for _, value := range cources {
			fmt.Println(strconv.Itoa(value.Number) + " Курс: ")
			streams := value.Streams
			for _, value := range streams {
				if len(value.Groups) == 1 {
					fmt.Println(value.Name)
				} else {
					var names []string
					for _, value := range value.Groups {
						names = append(names, value.Name)
					}
					fmt.Println(strings.Join(names, " + "))
				}
			}
		}
	}
	bot, _ := tg_bot.NewTelegramBot("")
	fmt.Println(bot.TgBot.Token)
	// bot.HandleUpdates()
}
