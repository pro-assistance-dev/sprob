package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Telegram — публикация в Telegram через Bot API.
//
// Токен — от @BotFather; бот должен быть участником чата (админом для закрытых).
// photo — файлами (multipart), не ссылками: не зависим от доступности URL.
type Telegram struct {
	Token  string
	ChatID string
	HTTP   *http.Client
	// APIBase — адрес Bot API (тесты подменяют на httptest). Пусто = боевой.
	APIBase string
}

// NewTelegram — клиент с явными кредами.
func NewTelegram(token, chatID string) *Telegram {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.MaxIdleConns = 16
	tr.MaxIdleConnsPerHost = 8
	tr.IdleConnTimeout = 90 * time.Second
	tr.TLSHandshakeTimeout = 20 * time.Second
	tr.ResponseHeaderTimeout = 90 * time.Second
	tr.ForceAttemptHTTP2 = true
	return &Telegram{
		Token:   strings.TrimSpace(token),
		ChatID:  strings.TrimSpace(chatID),
		HTTP:    &http.Client{Transport: tr},
		APIBase: "https://api.telegram.org",
	}
}

func (t *Telegram) Configured() bool { return t != nil && t.Token != "" && t.ChatID != "" }

func (t *Telegram) Reason() string {
	if t == nil || t.Token == "" {
		return "не задан токен Telegram"
	}
	if t.ChatID == "" {
		return "не задан чат Telegram"
	}
	return ""
}

const (
	tgMaxCaption    = 1024
	tgMaxText       = 4096
	tgMediaGroupMax = 10
	tgPerAttempt    = 120 * time.Second
	tgMaxAttempts   = 5
)

// Publish — опубликовать пост (фото, медиагруппы, текст). Возвращает id
// ПЕРВОГО сообщения (метка для последующего Edit).
func (t *Telegram) Publish(p Post) (string, error) {
	if !t.Configured() {
		return "", fmt.Errorf("publish/telegram: %s", t.Reason())
	}
	files, cleanup := PreparePhotos(p.PhotoFiles)
	if len(p.PhotoFiles) > 0 {
		defer cleanup()
	}
	switch {
	case len(files) == 0:
		id, err := t.sendMessage(p.Text)
		return strconv.FormatInt(id, 10), err
	case len(files) == 1:
		id, err := t.sendPhoto(p.Text, files[0])
		if err != nil {
			log.Printf("[publish/tg] sendPhoto не удалась (%s): %v — шлю текстом", files[0], err)
			if id2, err2 := t.sendMessage(p.Text); err2 == nil {
				return strconv.FormatInt(id2, 10), nil
			}
			return "", fmt.Errorf("фото и текст не ушли: %w", err)
		}
		return strconv.FormatInt(id, 10), nil
	default:
		id, err := t.sendAllPhotos(p.Text, files)
		return strconv.FormatInt(id, 10), err
	}
}

// Edit — отредактировать подпись ранее опубликованного поста (текст). Telegram
// позволяет править caption у фото/медиагруппы и text у текстового сообщения.
//
// ⚠️ Медиагруппа: caption первого сообщения; фото не меняем (это отдельная
// сложная операция) — правим текст/подпись. Если пост был текстовый — text.
func (t *Telegram) Edit(mark string, p Post) error {
	id, err := strconv.ParseInt(strings.TrimSpace(mark), 10, 64)
	if err != nil || id <= 0 {
		return fmt.Errorf("publish/telegram: плохая метка поста %q", mark)
	}
	// Сначала как caption (пост с фото), при ошибке — как text.
	if err := t.editMessageCaption(id, p.Text); err == nil {
		return nil
	}
	return t.editMessageText(id, p.Text)
}

func (t *Telegram) sendMessage(text string) (int64, error) {
	payload, _ := json.Marshal(map[string]any{
		"chat_id":                  t.ChatID,
		"text":                     TrimRunes(text, tgMaxText),
		"parse_mode":               "HTML",
		"disable_web_page_preview": false,
	})
	return t.call("sendMessage", "application/json", payload)
}

func (t *Telegram) sendPhoto(caption, file string) (int64, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("chat_id", t.ChatID)
	if strings.TrimSpace(caption) != "" {
		_ = w.WriteField("caption", TrimRunes(caption, tgMaxCaption))
		_ = w.WriteField("parse_mode", "HTML")
	}
	if err := addFile(w, "photo", file); err != nil {
		return 0, err
	}
	if err := w.Close(); err != nil {
		return 0, err
	}
	return t.call("sendPhoto", w.FormDataContentType(), buf.Bytes())
}

func (t *Telegram) sendAllPhotos(caption string, files []string) (int64, error) {
	var firstID int64
	for start := 0; start < len(files); start += tgMediaGroupMax {
		end := start + tgMediaGroupMax
		if end > len(files) {
			end = len(files)
		}
		chunk := files[start:end]
		capForChunk := ""
		if start == 0 {
			capForChunk = caption
		}
		var id int64
		var err error
		if len(chunk) == 1 {
			id, err = t.sendPhoto(capForChunk, chunk[0])
		} else {
			id, err = t.sendMediaGroup(capForChunk, chunk)
		}
		if err != nil {
			if start == 0 {
				if id2, err2 := t.sendMessage(caption); err2 == nil {
					return id2, nil
				}
				return 0, fmt.Errorf("медиагруппа и текст не ушли: %w", err)
			}
			log.Printf("[publish/tg] доп. медиагруппа не удалась: %v — остальные фото пропущены", err)
			break
		}
		if firstID == 0 {
			firstID = id
		}
	}
	return firstID, nil
}

func (t *Telegram) sendMediaGroup(caption string, files []string) (int64, error) {
	if len(files) > tgMediaGroupMax {
		files = files[:tgMediaGroupMax]
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("chat_id", t.ChatID)
	media := make([]map[string]any, 0, len(files))
	for i := range files {
		item := map[string]any{"type": "photo", "media": "attach://file" + strconv.Itoa(i)}
		if i == 0 && strings.TrimSpace(caption) != "" {
			item["caption"] = TrimRunes(caption, tgMaxCaption)
			item["parse_mode"] = "HTML"
		}
		media = append(media, item)
	}
	raw, _ := json.Marshal(media)
	_ = w.WriteField("media", string(raw))
	for i, f := range files {
		fw, err := w.CreateFormFile("file"+strconv.Itoa(i), baseName(f))
		if err != nil {
			return 0, err
		}
		fh, err := os.Open(f)
		if err != nil {
			return 0, err
		}
		_, cerr := io.Copy(fw, fh)
		_ = fh.Close()
		if cerr != nil {
			return 0, cerr
		}
	}
	if err := w.Close(); err != nil {
		return 0, err
	}
	return t.call("sendMediaGroup", w.FormDataContentType(), buf.Bytes())
}

func (t *Telegram) editMessageCaption(id int64, caption string) error {
	payload, _ := json.Marshal(map[string]any{
		"chat_id":    t.ChatID,
		"message_id": id,
		"caption":    TrimRunes(caption, tgMaxCaption),
		"parse_mode": "HTML",
	})
	_, err := t.call("editMessageCaption", "application/json", payload)
	if err != nil {
		// «message is not modified» — не ошибка по сути.
		if strings.Contains(err.Error(), "not modified") {
			return nil
		}
		return err
	}
	return nil
}

func (t *Telegram) editMessageText(id int64, text string) error {
	payload, _ := json.Marshal(map[string]any{
		"chat_id":    t.ChatID,
		"message_id": id,
		"text":       TrimRunes(text, tgMaxText),
		"parse_mode": "HTML",
	})
	_, err := t.call("editMessageText", "application/json", payload)
	if err != nil && strings.Contains(err.Error(), "not modified") {
		return nil
	}
	return err
}

func (t *Telegram) base() string {
	b := strings.TrimRight(strings.TrimSpace(t.APIBase), "/")
	if b == "" {
		b = "https://api.telegram.org"
	}
	return b
}

type tgResponse struct {
	OK          bool            `json:"ok"`
	Description string          `json:"description"`
	Result      json.RawMessage `json:"result"`
}

func (t *Telegram) call(method, contentType string, body []byte) (int64, error) {
	url := fmt.Sprintf("%s/bot%s/%s", t.base(), t.Token, method)
	var lastErr error
	for attempt := 1; attempt <= tgMaxAttempts; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), tgPerAttempt)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			cancel()
			return 0, err
		}
		req.Header.Set("Content-Type", contentType)
		resp, err := t.HTTP.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			if !transient(err) || attempt == tgMaxAttempts {
				break
			}
			sleepBackoff(attempt)
			continue
		}
		raw, rerr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		cancel()
		if rerr != nil {
			lastErr = rerr
			if !transient(rerr) || attempt == tgMaxAttempts {
				break
			}
			sleepBackoff(attempt)
			continue
		}
		var out tgResponse
		if err := json.Unmarshal(raw, &out); err != nil {
			lastErr = fmt.Errorf("publish/telegram %s: разбор (%d): %w", method, resp.StatusCode, err)
			if (resp.StatusCode >= 500 || resp.StatusCode == 0) && attempt < tgMaxAttempts {
				sleepBackoff(attempt)
				continue
			}
			return 0, lastErr
		}
		if out.OK {
			return firstMessageID(out.Result), nil
		}
		lastErr = fmt.Errorf("publish/telegram %s: %s", method, out.Description)
		if (resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests) && attempt < tgMaxAttempts {
			sleepBackoff(attempt)
			continue
		}
		return 0, lastErr
	}
	return 0, lastErr
}

// --- общие хелперы (используются и telegram.go, и ok.go) ---

func addFile(w *multipart.Writer, field, path string) error {
	fw, err := w.CreateFormFile(field, baseName(path))
	if err != nil {
		return err
	}
	fh, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = fh.Close() }()
	_, err = io.Copy(fw, fh)
	return err
}

func baseName(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		return p[i+1:]
	}
	return p
}

func firstMessageID(raw json.RawMessage) int64 {
	if len(raw) == 0 {
		return 0
	}
	if raw[0] == '[' {
		var arr []struct {
			MessageID int64 `json:"message_id"`
		}
		if err := json.Unmarshal(raw, &arr); err == nil && len(arr) > 0 {
			return arr[0].MessageID
		}
		return 0
	}
	var one struct {
		MessageID int64 `json:"message_id"`
	}
	if err := json.Unmarshal(raw, &one); err == nil {
		return one.MessageID
	}
	return 0
}

func transient(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	for _, f := range []string{"eof", "i/o timeout", "connection reset", "connection refused",
		"timeout", "broken pipe", "no route to host", "network is unreachable",
		"tls handshake timeout", "temporarily unavailable", "context deadline exceeded"} {
		if strings.Contains(s, f) {
			return true
		}
	}
	return false
}

func sleepBackoff(attempt int) {
	time.Sleep(time.Duration(1<<attempt) * time.Second)
}
