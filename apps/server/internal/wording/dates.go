package wording

import (
	"strconv"
	"strings"
	"time"
)

// A dateForm is how a language writes a day and a time on it, with the names
// the months have inside a date.
type dateForm struct{ day, clock, months string }

var dates = map[string]dateForm{
	English: {"{month} {day}, {year}", " at ", "January February March April May June July August September October November December"},
	"ar":    {"{day} {month} {year}", "، ", "يناير فبراير مارس أبريل مايو يونيو يوليو أغسطس سبتمبر أكتوبر نوفمبر ديسمبر"},
	"de":    {"{day}. {month} {year}", " um ", "Januar Februar März April Mai Juni Juli August September Oktober November Dezember"},
	"es":    {"{day} de {month} de {year}", " a las ", "enero febrero marzo abril mayo junio julio agosto septiembre octubre noviembre diciembre"},
	"fr":    {"{day} {month} {year}", " à ", "janvier février mars avril mai juin juillet août septembre octobre novembre décembre"},
	"it":    {"{day} {month} {year}", " alle ore ", "gennaio febbraio marzo aprile maggio giugno luglio agosto settembre ottobre novembre dicembre"},
	"ja":    {"{year}年{month}月{day}日", " ", "1 2 3 4 5 6 7 8 9 10 11 12"},
	"ko":    {"{year}년 {month}월 {day}일", " ", "1 2 3 4 5 6 7 8 9 10 11 12"},
	"pl":    {"{day} {month} {year}", " o ", "stycznia lutego marca kwietnia maja czerwca lipca sierpnia września października listopada grudnia"},
	"pt":    {"{day} de {month} de {year}", " às ", "janeiro fevereiro março abril maio junho julho agosto setembro outubro novembro dezembro"},
	"pt-BR": {"{day} de {month} de {year}", " às ", "janeiro fevereiro março abril maio junho julho agosto setembro outubro novembro dezembro"},
	"ru":    {"{day} {month} {year}", ", ", "января февраля марта апреля мая июня июля августа сентября октября ноября декабря"},
	"sk":    {"{day}. {month} {year}", " o ", "januára februára marca apríla mája júna júla augusta septembra októbra novembra decembra"},
	"tr":    {"{day} {month} {year}", ", ", "Ocak Şubat Mart Nisan Mayıs Haziran Temmuz Ağustos Eylül Ekim Kasım Aralık"},
	"zh":    {"{year}年{month}月{day}日", " ", "1 2 3 4 5 6 7 8 9 10 11 12"},
	"zh-TW": {"{year}年{month}月{day}日", " ", "1 2 3 4 5 6 7 8 9 10 11 12"},
}

// Date writes the moment's day, in the time zone it carries.
func (w Words) Date(moment time.Time) string {
	form := dates[w.language]
	return strings.NewReplacer(
		"{day}", strconv.Itoa(moment.Day()),
		"{month}", strings.Fields(form.months)[moment.Month()-1],
		"{year}", strconv.Itoa(moment.Year()),
	).Replace(form.day)
}

// Time writes a moment, in UTC.
func (w Words) Time(moment time.Time) string {
	moment = moment.UTC()
	return w.Date(moment) + dates[w.language].clock + moment.Format("15:04 UTC")
}
