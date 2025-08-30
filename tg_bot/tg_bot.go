package tg_bot

import "github.com/go-telegram-bot-api/telegram-bot-api"

type TgBot struct {
	TgBot   *tgbotapi.BotAPI
	Updates tgbotapi.UpdatesChannel
}

func NewTelegramBot(token string) (*TgBot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	t := tgbotapi.NewUpdate(0)
	t.Timeout = 60

	updates, err := bot.GetUpdatesChan(t)
	if err != nil {
		return nil, err
	}

	return &TgBot{bot, updates}, nil
}

func (tgbot *TgBot) HandleUpdates() {
	for update := range tgbot.Updates {
		if update.Message.Command() == "start" {
			tgbot.HandleStart(update.Message)
		}
	}
}

func (tgbot *TgBot) HandleStart(mess *tgbotapi.Message) {
	msg := tgbotapi.NewMessage(mess.Chat.ID, "Hello, user")
	tgbot.TgBot.Send(msg)
}
