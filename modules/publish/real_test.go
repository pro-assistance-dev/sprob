package publish

import "testing"

// TestBuildText_RealVKForms — реальные формы ВК-ссылок (как в импорте):
// упоминание клуба, человека, статьи — кликабельны; ссылка на сам пост — нет.
func TestBuildText_RealVKForms(t *testing.T) {
	body := "Спасибо [club204353467|СРЕДНЕВЕКОВКА] и [id519984931|Марьяна Ерофеева]! " +
		"Подробнее: [https://vk.ru/@article|статья]. Оригинал: https://vk.ru/wall-204353467_2284"
	links := []Link{
		{Text: "СРЕДНЕВЕКОВКА", Href: "https://vk.com/club204353467"},
		{Text: "Марьяна Ерофеева", Href: "https://vk.com/id519984931"},
		{Text: "статья", Href: "https://vk.ru/@article"},
		{Text: "https://vk.ru/wall-204353467_2284", Href: "https://vk.ru/wall-204353467_2284"},
	}
	// Эмулируем то, что кладёт vkimport: тело уже без разметки (подписи), links рядом.
	cleanBody := "Спасибо СРЕДНЕВЕКОВКА и Марьяна Ерофеева! Подробнее: статья. Оригинал: https://vk.ru/wall-204353467_2284"
	_ = body // исходник для наглядности

	html := BuildText("Пост", cleanBody, links, ModeHTML)
	for _, want := range []string{
		`<a href="https://vk.com/club204353467">СРЕДНЕВЕКОВКА</a>`,
		`<a href="https://vk.com/id519984931">Марьяна Ерофеева</a>`,
		`<a href="https://vk.ru/@article">статья</a>`,
	} {
		if !contains(html, want) {
			t.Fatalf("нет ссылки %q в:\n%s", want, html)
		}
	}
	if contains(html, `wall-204353467_2284</a>`) {
		t.Fatalf("ссылку на сам пост не должны оборачивать:\n%s", html)
	}
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
