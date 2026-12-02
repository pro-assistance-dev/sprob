package publish

import (
	"html"
	"net/url"
	"strings"
)

// BuildText — собрать текст поста из заголовка, тела и ссылок.
//
// ⚠️ 02.12.2026 (владелец: «тг и ок должны ссылаться»). Внутренние ссылки ВК
// (упоминания сообществ, людей, статьи) — это ОСМЫСЛЕННЫЕ адреса, их надо
// сохранять кликабельными. НО ссылку на САМ пост-источник (`vk.com/wall-<g>_<id>`
// или `vk.ru/wall-…`) в дублирующий пост ставить НЕЛЬЗЯ — там тот же пост,
// получится ссылка на себя же в другой сети.
//
// Режимы:
//   - modeHTML (Telegram): ссылки — `<a href="…">подпись</a>`; текст экранируется.
//   - modePlain (ОК): ссылки — просто подписи, адреса отбрасываются (ОК в
//     media.text разметку не понимает), но подписи остаются читаемыми.
func BuildText(title, body string, links []Link, mode Mode) string {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)

	if mode == ModeHTML {
		var b strings.Builder
		if title != "" {
			b.WriteString("<b>")
			b.WriteString(html.EscapeString(title))
			b.WriteString("</b>\n\n")
		}
		bodyHTML, trailing := applyHTMLLinks(html.EscapeString(body), links)
		b.WriteString(bodyHTML)
		// Ссылки, чьей подписи НЕТ в теле (например «Читать на сайте»),
		// выводим отдельными строками в конце — иначе они потеряются.
		for _, a := range trailing {
			b.WriteString("\n\n")
			b.WriteString(a)
		}
		return strings.TrimSpace(b.String())
	}

	// plain (ОК): заголовок + тело, ссылки — только подписи (адрес не нужен).
	var b strings.Builder
	if title != "" {
		b.WriteString(title)
		b.WriteString("\n\n")
	}
	b.WriteString(applyPlainLinks(body, links))
	return strings.TrimSpace(b.String())
}

// Mode — как канал понимает текст.
type Mode int

const (
	// ModeHTML — Telegram (parse_mode=HTML).
	ModeHTML Mode = iota
	// ModePlain — ОК (media.text, без разметки).
	ModePlain
)

// applyHTMLLinks — первый раз каждый адрес из links оборачиваем в <a>.
//
// ⚠️ body уже экранирован. Подписи в теле лежат как текст (ВК-импорт вырезал
// адрес), поэтому ищем подпись и заменяем на ссылку. Ссылки на сам пост
// (IsSelfPost) отбрасываем. Возвращает тело и список «хвостовых» ссылок (чья
// подпись в теле НЕ встретилась) — их надо дописать в конце.
func applyHTMLLinks(escapedBody string, links []Link) (string, []string) {
	out := escapedBody
	var trailing []string
	seen := make(map[string]bool, len(links))
	for _, l := range links {
		label := strings.TrimSpace(l.Text)
		href := strings.TrimSpace(l.Href)
		if label == "" || href == "" || IsSelfPost(href) {
			continue
		}
		if seen[href] {
			continue
		}
		seen[href] = true
		escLabel := html.EscapeString(label)
		anchor := `<a href="` + html.EscapeString(href) + `">` + escLabel + `</a>`
		if strings.Contains(out, escLabel) {
			out = strings.Replace(out, escLabel, anchor, 1)
		} else {
			// подписи нет в тексте — вынести ссылку в конец
			trailing = append(trailing, anchor)
		}
	}
	return out, trailing
}

// applyPlainLinks — для ОК: подписи остаются текстом; ссылку на пост-источник
// (и голый URL к нему) убираем из тела, если он торчит отдельной строкой.
func applyPlainLinks(body string, links []Link) string {
	// Убираем ссылки на сам пост: они бесполезны в дубле.
	for _, l := range links {
		if IsSelfPost(l.Href) && strings.TrimSpace(l.Text) != "" {
			body = strings.ReplaceAll(body, l.Text, "")
		}
	}
	body = strings.ReplaceAll(body, "\n\n\n", "\n\n")
	return strings.TrimSpace(body)
}

// IsSelfPost — адрес ссылается на сам пост в ВК (`/wall-…_…`, `/wall…`).
//
// ⚠️ ВК-импорт кладёт в `links` и голые URL (`SplitBareURLs`), в том числе
// ссылку на источник. В дубль её не ставим.
func IsSelfPost(href string) bool {
	u, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Host)
	if !strings.HasSuffix(host, "vk.com") && !strings.HasSuffix(host, "vk.ru") && !strings.HasSuffix(host, "vk.me") {
		return false
	}
	path := strings.ToLower(u.Path)
	return strings.Contains(path, "/wall")
}
