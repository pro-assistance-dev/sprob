package publish

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

// OK — публикация в Одноклассники через mediatopic.post (+ photosV2 для фото).
//
// ⚠️ Формат (проверено живым прогоном 02.12.2026, ср. server/okpost):
//   - mediatopic.post с type=GROUP_THEME (иначе пост уйдёт в ЛИЧНЫЙ профиль);
//   - attachment = {"media":[{"type":"text",...}, {"type":"photo","list":[{"id":"<token>"}]}, …]};
//   - token фото берётся из ОТВЕТА загрузки (photosV2.getUploadUrl → upload),
//     НЕ assigned_photo_id и не photoId.
type OK struct {
	ApplicationKey    string
	ApplicationSecret string
	AccessToken       string
	GroupID           string
	HTTP              *http.Client
	// APIBase — адрес fb.do (тесты подменяют). Пусто = боевой.
	APIBase string
}

// NewOK — клиент с явными кредами.
func NewOK(appKey, appSecret, accessToken, groupID string) *OK {
	return &OK{
		ApplicationKey:    strings.TrimSpace(appKey),
		ApplicationSecret: strings.TrimSpace(appSecret),
		AccessToken:       strings.TrimSpace(accessToken),
		GroupID:           strings.TrimSpace(groupID),
		HTTP:              &http.Client{Timeout: 120 * time.Second},
		APIBase:           "https://api.ok.ru/fb.do",
	}
}

func (o *OK) Configured() bool {
	return o != nil && o.ApplicationKey != "" && o.ApplicationSecret != "" &&
		o.AccessToken != "" && o.GroupID != ""
}

func (o *OK) Reason() string {
	if o == nil || o.ApplicationKey == "" {
		return "не задан OK_APPLICATION_KEY"
	}
	if o.ApplicationSecret == "" {
		return "не задан OK_APPLICATION_SECRET"
	}
	if o.AccessToken == "" {
		return "не задан OK_ACCESS_TOKEN"
	}
	if o.GroupID == "" {
		return "не задан OK_GROUP_ID"
	}
	return ""
}

const okMaxText = 20000

// Publish — опубликовать пост (текст + фото файлами) на стену группы.
func (o *OK) Publish(p Post) (string, error) {
	if !o.Configured() {
		return "", fmt.Errorf("publish/ok: %s", o.Reason())
	}
	files, cleanup := PreparePhotos(p.PhotoFiles)
	if len(p.PhotoFiles) > 0 {
		defer cleanup()
	}
	var tokens []string
	for _, f := range files {
		tok, err := o.uploadPhoto(f)
		if err != nil {
			// одно битое фото не роняет пост.
			continue
		}
		tokens = append(tokens, tok)
	}
	att := buildOKAttachment(p.Text, tokens)
	params := map[string]string{
		"attachment": att,
		"gid":        o.GroupID,
		"type":       "GROUP_THEME",
	}
	return o.call("mediatopic.post", params)
}

// Edit — ОК не поддерживает правку поста через этот API — возвращаем
// ErrEditUnsupported (вызывающий пересоздаёт пост, если нужно).
func (o *OK) Edit(mark string, p Post) error { return ErrEditUnsupported }

func (o *OK) base() string {
	b := strings.TrimRight(strings.TrimSpace(o.APIBase), "/")
	if b == "" {
		b = "https://api.ok.ru/fb.do"
	}
	return b
}

// uploadPhoto — getUploadUrl → upload → token.
func (o *OK) uploadPhoto(path string) (string, error) {
	raw, err := o.callRaw("photosV2.getUploadUrl", map[string]string{"gid": o.GroupID})
	if err != nil {
		return "", err
	}
	var up struct {
		UploadURL string   `json:"upload_url"`
		PhotoIDs  []string `json:"photo_ids"`
	}
	if err := json.Unmarshal(raw, &up); err != nil {
		return "", fmt.Errorf("publish/ok getUploadUrl: %w", err)
	}
	if up.UploadURL == "" || len(up.PhotoIDs) == 0 {
		return "", fmt.Errorf("publish/ok getUploadUrl: пустой ответ")
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", baseName(path))
	if err != nil {
		return "", err
	}
	fh, err := os.Open(path)
	if err != nil {
		return "", err
	}
	_, cerr := io.Copy(fw, fh)
	_ = fh.Close()
	if cerr != nil {
		return "", cerr
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, up.UploadURL, &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := o.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out struct {
		Photos map[string]struct {
			Token string `json:"token"`
		} `json:"photos"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("publish/ok upload: %w", err)
	}
	for _, pid := range up.PhotoIDs {
		if p, ok := out.Photos[pid]; ok && p.Token != "" {
			return p.Token, nil
		}
	}
	for _, p := range out.Photos {
		if p.Token != "" {
			return p.Token, nil
		}
	}
	return "", fmt.Errorf("publish/ok upload: нет token в ответе")
}

// buildOKAttachment — media: text + по photo-элементу на каждое фото.
func buildOKAttachment(text string, tokens []string) string {
	media := []map[string]any{
		{"type": "text", "text": TrimRunes(strings.TrimSpace(text), okMaxText)},
	}
	for _, tok := range tokens {
		if strings.TrimSpace(tok) == "" {
			continue
		}
		media = append(media, map[string]any{
			"type": "photo",
			"list": []map[string]any{{"id": tok}},
		})
	}
	raw, _ := json.Marshal(map[string]any{"media": media})
	return string(raw)
}

// signRequest — подпись ОК: MD5(sortedParams + MD5(access_token+secret)).
func (o *OK) signRequest(form url.Values) string {
	form.Del("sig")
	keys := make([]string, 0, len(form))
	for k := range form {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(k)
		b.WriteString("=")
		b.WriteString(form.Get(k))
	}
	inner := md5.Sum([]byte(o.AccessToken + o.ApplicationSecret))
	innerHex := hex.EncodeToString(inner[:])
	outer := md5.Sum([]byte(b.String() + innerHex))
	return hex.EncodeToString(outer[:])
}

func (o *OK) form(method string, params map[string]string) url.Values {
	f := url.Values{}
	for k, v := range params {
		f.Set(k, v)
	}
	f.Set("application_key", o.ApplicationKey)
	f.Set("method", method)
	f.Set("access_token", o.AccessToken)
	f.Set("format", "json")
	f.Set("sig", o.signRequest(f))
	return f
}

// call — mediatopic.post, возвращает id поста.
func (o *OK) call(method string, params map[string]string) (string, error) {
	raw, err := o.post(method, params)
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(raw))
	if strings.HasPrefix(s, `"`) {
		var out string
		if json.Unmarshal(raw, &out) == nil && out != "" {
			return out, nil
		}
	}
	var obj struct {
		ID    json.RawMessage `json:"id"`
		Error int             `json:"error_code"`
		Msg   string          `json:"error_msg"`
	}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return "", fmt.Errorf("publish/ok: разбор ответа: %w", err)
	}
	if obj.Error != 0 {
		return "", fmt.Errorf("publish/ok %s: ошибка %d: %s", method, obj.Error, obj.Msg)
	}
	var id string
	if json.Unmarshal(obj.ID, &id) == nil {
		return id, nil
	}
	return strings.Trim(string(obj.ID), `"`), nil
}

func (o *OK) callRaw(method string, params map[string]string) ([]byte, error) {
	raw, err := o.post(method, params)
	if err != nil {
		return nil, err
	}
	var probe struct {
		Error int    `json:"error_code"`
		Msg   string `json:"error_msg"`
	}
	if json.Unmarshal(raw, &probe) == nil && probe.Error != 0 {
		return nil, fmt.Errorf("publish/ok %s: ошибка %d: %s", method, probe.Error, probe.Msg)
	}
	return raw, nil
}

func (o *OK) post(method string, params map[string]string) ([]byte, error) {
	body := o.form(method, params).Encode()
	var lastErr error
	for attempt := 1; attempt <= 4; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.base(), strings.NewReader(body))
		if err != nil {
			cancel()
			return nil, err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := o.HTTP.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			if !transient(err) || attempt == 4 {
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
			if !transient(rerr) || attempt == 4 {
				break
			}
			sleepBackoff(attempt)
			continue
		}
		return raw, nil
	}
	return nil, lastErr
}
