package publish

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestIsSelfPost — ссылки на сам пост ВК распознаются, чужие — нет.
func TestIsSelfPost(t *testing.T) {
	cases := map[string]bool{
		"https://vk.com/wall-204353467_2284": true,
		"https://vk.ru/wall-204353467_2284":  true,
		"https://vk.com/club204353467":       false,
		"https://vk.com/id519984931":         false,
		"https://vk.ru/@some_article":        false,
		"https://srednevekovka.ru/news/vk-1": false,
	}
	for href, want := range cases {
		if got := IsSelfPost(href); got != want {
			t.Errorf("IsSelfPost(%q)=%v, ждали %v", href, got, want)
		}
	}
}

// TestBuildTextHTML — заголовок жирный, упоминание → <a>, ссылка на пост
// отброшена, текст экранирован.
func TestBuildTextHTML(t *testing.T) {
	links := []Link{
		{Text: "СРЕДНЕВЕКОВКА", Href: "https://vk.com/club204353467"},
		{Text: "https://vk.ru/wall-204353467_2284", Href: "https://vk.ru/wall-204353467_2284"},
	}
	out := BuildText("Заголовок <2026>", "Спасибо СРЕДНЕВЕКОВКА за пост https://vk.ru/wall-204353467_2284", links, ModeHTML)
	if !strings.Contains(out, "<b>Заголовок &lt;2026&gt;</b>") {
		t.Fatalf("заголовок не экранирован/не жирный: %q", out)
	}
	if !strings.Contains(out, `<a href="https://vk.com/club204353467">СРЕДНЕВЕКОВКА</a>`) {
		t.Fatalf("упоминание не стало ссылкой: %q", out)
	}
	if strings.Contains(out, "wall-204353467_2284</a>") {
		t.Fatalf("ссылку на сам пост не должны оборачивать: %q", out)
	}
}

// TestBuildTextPlain — режим ОК: без тегов, подпись упоминания остаётся.
func TestBuildTextPlain(t *testing.T) {
	links := []Link{{Text: "СРЕДНЕВЕКОВКА", Href: "https://vk.com/club204353467"}}
	out := BuildText("Заг", "Спасибо СРЕДНЕВЕКОВКА", links, ModePlain)
	if strings.Contains(out, "<a") || strings.Contains(out, "<b") {
		t.Fatalf("в plain не должно быть тегов: %q", out)
	}
	if !strings.Contains(out, "Спасибо СРЕДНЕВЕКОВКА") {
		t.Fatalf("подпись потерялась: %q", out)
	}
}

// TestBuildOKAttachment — media[0]=text, дальше photo list[{id:token}].
func TestBuildOKAttachment(t *testing.T) {
	raw := buildOKAttachment("привет", []string{"tokA", "tokB"})
	var att struct {
		Media []struct {
			Type string `json:"type"`
			Text string `json:"text"`
			List []struct {
				ID string `json:"id"`
			} `json:"list"`
		} `json:"media"`
	}
	if err := json.Unmarshal([]byte(raw), &att); err != nil {
		t.Fatalf("attachment не JSON: %v", err)
	}
	if len(att.Media) != 3 || att.Media[0].Type != "text" {
		t.Fatalf("media неверно: %+v", att.Media)
	}
	if att.Media[1].Type != "photo" || att.Media[1].List[0].ID != "tokA" {
		t.Fatalf("photo1 неверно: %+v", att.Media[1])
	}
	if att.Media[2].List[0].ID != "tokB" {
		t.Fatalf("photo2 неверно: %+v", att.Media[2])
	}
}

// TestTrimRunes — по рунам, не байтам.
func TestTrimRunes(t *testing.T) {
	s := strings.Repeat("я", 100)
	got := TrimRunes(s, 10)
	if len([]rune(got)) != 10 || !strings.HasSuffix(got, "…") {
		t.Fatalf("TrimRunes: %q (рун %d)", got, len([]rune(got)))
	}
	if TrimRunes("коротко", 100) != "коротко" {
		t.Fatal("короткую строку менять нельзя")
	}
}
