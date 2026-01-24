package handlers

import (
	"context"
	"fmt"
	"log"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/gocolly/colly"

	"tg_bot/pkg/utils"
)

func SendCatHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	randomCode := utils.RandomChoice(utils.HttpCodes)
	imageURL := fmt.Sprintf("https://http.cat/%d.jpg", randomCode)

	b.SendPhoto(ctx, &bot.SendPhotoParams{
		ChatID:  update.Message.Chat.ID,
		Photo:   &models.InputFileString{Data: imageURL},
		Caption: fmt.Sprintf("HTTP %d", randomCode),
	})
}

func SendHelloHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "Приветствую! Я БутБот и я могу с тобой поделится расписанием.\nВот мой список команд:\n/get – расписание\n/cat – что-то интересное...\n\nСкорее всего будут добавляться новые команды",
	})

}

func Hellohandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "здарова",
		// MessageEffectID: "5046589136895476101",
		ParseMode: models.ParseModeMarkdown,
	})
}

func Handler(ctx context.Context, b *bot.Bot, update *models.Update) {
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   WebHandler(),
		// MessageEffectID: "5046509860389126442",
		ParseMode: models.ParseModeHTML,
	})
}

func WebHandler() string {
	today, tomorrow := utils.GetFormatPDFTime()

	c := colly.NewCollector()
	c.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"

	var result string

	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		href := e.Attr("href")
		fullLink := "https://co-kudrovo-r41.gosweb.gosuslugi.ru" + href
		if msg := utils.PreparationMessage(fullLink, today, tomorrow, e); msg != "" {
			result = msg
			log.Print(result)
		}
	})

	c.OnRequest(func(r *colly.Request) {
		log.Printf("Парсим страницу: %s", r.URL)
	})

	c.OnError(func(r *colly.Response, err error) {
		log.Printf("Ошибка: %v", err)
	})

	err := c.Visit("https://co-kudrovo-r41.gosweb.gosuslugi.ru/glavnoe/raspisanie/")
	if err != nil {
		log.Printf("Не удалось загрузить страницу: %v", err)
		return "Не удалось загрузить страницу"
	}

	c.Wait()

	if result == "" {
		return "Расписание не найдено"
	}

	return result
}
