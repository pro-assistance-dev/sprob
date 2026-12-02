// Package publish — публикация постов ленты во внешние каналы (Telegram, ОК).
//
// ⚠️ ЗАЧЕМ (перенос из sred 02.12.2026). Раньше постинг жил двумя пакетами
// внутри проекта sred (`server/tgpost`, `server/okpost`) и дублировал общую
// логику (подготовка текста, ресайз фото, работа с ВК-ссылками, ретраи).
// Владелец просил НЕ дублировать это в других проектах — поэтому логика
// вынесена в общий `sprob/modules/publish` с единым интерфейсом `Publisher`.
//
// Структура:
//   - common.go      — тип Post, интерфейс Publisher, сборка текста и ссылок,
//     ресайз фото (общее для всех каналов);
//   - telegram.go    — Telegram Bot API;
//   - ok.go          — Одноклассники (mediatopic.post + photosV2);
//   - publish_test.go — общие тесты (текст/ссылки/ресайз/форматы).
//
// Правила каналов различаются (HTML vs plain, лимиты, медиагруппы), но ВХОД
// один — `Post{Text, PhotoFiles}`. Ссылки на упоминания ВК и на сайт
// собираются здесь же, одинаково для всех каналов.
package publish

import (
	"image"
	"os"
	"strings"

	"github.com/disintegration/imaging"
)

// Post — один пост на публикацию во внешний канал.
//
// Текст готовится вызывающим (обычно из новости ВК): заголовок + тело, уже с
// подставленными ссылками (см. BuildText). PhotoFiles — локальные файлы; канал
// сам уменьшит их перед загрузкой (PreparePhoto).
type Post struct {
	// Text — готовый текст (plain; канал сам решит, как размечать).
	Text string
	// PhotoFiles — локальные пути к файлам. Меньше N — идут как есть,
	// крупные уменьшаются (PreparePhoto) перед загрузкой.
	PhotoFiles []string
}

// Publisher — канал, умеющий опубликовать Post и (опционально) отредактировать
// ранее опубликованный по метке.
type Publisher interface {
	// Configured — можно ли публиковать (заданы креды).
	Configured() bool
	// Reason — почему не сконфигурирован (для лога).
	Reason() string
	// Publish — опубликовать пост, вернуть метку (id сообщения/поста).
	Publish(p Post) (mark string, err error)
	// Edit — обновить ранее опубликованный пост (mark из Publish). Если канал
	// не умеет — вернуть ErrEditUnsupported.
	Edit(mark string, p Post) error
}

// ErrEditUnsupported — канал не поддерживает редактирование (или нельзя).
var ErrEditUnsupported = errString("publish: редактирование не поддерживается")

type errString string

func (e errString) Error() string { return string(e) }

// Link — подпись и адрес для восстановления кликабельных ссылок в тексте.
type Link struct {
	Text string
	Href string
}

// PhotoMaxSide — длинная сторона фото после ресайза (как в tgpost/okpost).
//
// ⚠️ Фото ВК 2–3 МБ; из РФ Telegram рвёт крупные аплоады (EOF/timeout), ОК
// тоже капризничает. 1280px + q82 → ~150–250 КБ, аплоад надёжен и быстр.
const PhotoMaxSide = 1280

// PhotoQuality — качество JPEG после ресайза.
const PhotoQuality = 82

// PreparePhoto — уменьшить фото во временный файл; при любой ошибке вернуть
// ОРИГИНАЛ (лучше большое фото, чем пост без картинки).
//
// Возвращает путь для отправки и cleanup (удалить tmp). Оригинал не трогаем.
func PreparePhoto(src string) (path string, cleanup func()) {
	noop := func() {}
	f, err := os.Open(src)
	if err != nil {
		return src, noop
	}
	img, err := imaging.Decode(f, imaging.AutoOrientation(true))
	_ = f.Close()
	if err != nil {
		return src, noop
	}
	if img.Bounds().Dx() <= PhotoMaxSide && img.Bounds().Dy() <= PhotoMaxSide {
		return src, noop
	}
	var resized image.Image
	if img.Bounds().Dx() >= img.Bounds().Dy() {
		resized = imaging.Resize(img, PhotoMaxSide, 0, imaging.Lanczos)
	} else {
		resized = imaging.Resize(img, 0, PhotoMaxSide, imaging.Lanczos)
	}
	tmp, err := os.CreateTemp("", "pub-*.jpg")
	if err != nil {
		return src, noop
	}
	name := tmp.Name()
	_ = tmp.Close()
	if err := imaging.Save(resized, name, imaging.JPEGQuality(PhotoQuality)); err != nil {
		_ = os.Remove(name)
		return src, noop
	}
	return name, func() { _ = os.Remove(name) }
}

// PreparePhotos — прогнать все файлы через PreparePhoto; вернуть пути и общий
// cleanup. Несуществующие/пустые файлы отбрасываются.
func PreparePhotos(files []string) ([]string, func()) {
	out := make([]string, 0, len(files))
	cleanups := make([]func(), 0, len(files))
	for _, p := range files {
		if st, err := os.Stat(p); err != nil || st.Size() == 0 || st.IsDir() {
			continue
		}
		np, c := PreparePhoto(p)
		out = append(out, np)
		cleanups = append(cleanups, c)
	}
	return out, func() {
		for _, c := range cleanups {
			c()
		}
	}
}

// TrimRunes — обрезка по РУНАМ (не байтам): срез по байтам режет кириллицу
// пополам и ломает парсер канала.
func TrimRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return strings.TrimRight(string(r[:n-1]), " \n\t") + "…"
}
