package utils

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/gocolly/colly"
)

func PreparationMessage(href, today, tomorrow string, e *colly.HTMLElement) string {
	text := strings.TrimSpace(e.Text)
	switch {
	case strings.Contains(text, tomorrow):
		return fmt.Sprintf("📅 <b>Расписание на завтра найдено!</b>\n\n%s\n\n🔗 <a href=\"%s\">Открыть PDF</a>", text, href)
	case strings.Contains(text, today):
		return fmt.Sprintf("📅 <b>Расписание на завтра не найдено, найдено на сегодня!</b>\n\n%s\n\n🔗 <a href=\"%s\">Открыть PDF</a>", text, href)
	case strings.Contains(text, "Замена"):
		return fmt.Sprintf("⚠️ <b>Найдено только такое расписание!</b>\n\n%s\n\n🔗 <a href=\"%s\">Открыть PDF</a>", text, href)
	}
	return ""
}

var HttpCodes = []int{
	100, 101, 102, 103,
	200, 201, 202, 203, 204, 205, 206, 207, 208, 226,
	300, 301, 302, 303, 304, 305, 306, 307, 308,
	400, 401, 402, 403, 404, 405, 406, 407, 408, 409, 410,
	411, 412, 413, 414, 415, 416, 417, 418, 421, 422, 423,
	424, 425, 426, 428, 429, 431, 451,
	500, 501, 502, 503, 504, 505, 506, 507, 508, 510, 511,
}

func RandomChoice(codes []int) int {
	if len(codes) == 0 {
		return 0
	}
	return codes[rand.Intn(len(codes))]
}

func Choice[T any](slice []T) T {
	if len(slice) == 0 {
		var zero T
		return zero
	}
	return slice[rand.Intn(len(slice))]
}
func GetFormatPDFTime() (string, string) {
	today := time.Now()
	tomorrow := today.Add(24 * time.Hour)

	strToday := today.Format("2.01")
	strTomorrow := tomorrow.Format("2.01")

	return strToday, strTomorrow
}
