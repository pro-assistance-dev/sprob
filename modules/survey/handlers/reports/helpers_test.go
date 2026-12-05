package reports

import (
	"testing"

	forms "github.com/pro-assistance-dev/sprob/modules/forms/models"
	basemodels "github.com/pro-assistance-dev/sprob/models"

	"github.com/google/uuid"
)

// ноль-uuid обёртка (NullUUID c Valid=false — как у незаполненного поля).
func nullID(id uuid.UUID) uuid.NullUUID {
	return uuid.NullUUID{UUID: id, Valid: true}
}

func newField(id uuid.UUID, name, code, valueType string) *forms.Field {
	return &forms.Field{
		ID:        nullID(id),
		Name:      name,
		Code:      code,
		ValueType: &basemodels.ValueType{Name: valueType},
	}
}

// buildAnswers — порядок полей, подписи вариантов, пропуск незаполненных.
func TestBuildAnswers_RadioAndText(t *testing.T) {
	radioField := newField(uuid.New(), "Согласие", "consent", "radio")
	textField := newField(uuid.New(), "Комментарий", "comment", "text")
	missingField := newField(uuid.New(), "Пусто", "empty", "text")

	variantID := uuid.New()
	fieldFill := &forms.FieldFill{
		FieldID:         radioField.ID,
		AnswerVariantId: nullID(variantID),
	}
	textFill := &forms.FieldFill{
		FieldID:     textField.ID,
		ValueString: "Всё хорошо",
	}
	fills := forms.FieldFills{fieldFill, textFill}
	variantNames := map[uuid.NullUUID]string{nullID(variantID): "Да"}

	fields := forms.Fields{radioField, textField, missingField}
	answers := buildAnswers(fields, fills, variantNames)

	if len(answers) != 2 {
		t.Fatalf("ожидали 2 ответа (незаполненное поле пропускается), получили %d: %+v", len(answers), answers)
	}
	if answers[0].Value != "Да" {
		t.Errorf("радио: ожидали подпись варианта «Да», получили %q", answers[0].Value)
	}
	if answers[0].Name != "Согласие" || answers[0].Code != "consent" {
		t.Errorf("радио: неверные name/code: %+v", answers[0])
	}
	if answers[0].FieldID != radioField.ID.UUID.String() {
		t.Errorf("радио: FieldID = %q, ожидали %q", answers[0].FieldID, radioField.ID.UUID.String())
	}
	if answers[1].Value != "Всё хорошо" {
		t.Errorf("текст: ожидали «Всё хорошо», получили %q", answers[1].Value)
	}
}

// FieldAnswerText — набор вариантов склеивается через «; ».
func TestFieldAnswerText_Set(t *testing.T) {
	field := newField(uuid.New(), "Дни", "days", "set")
	v1, v2 := uuid.New(), uuid.New()
	fill := &forms.FieldFill{
		FieldID: field.ID,
		SelectedAnswerVariants: forms.SelectedAnswerVariants{
			{AnswerVariantID: nullID(v1)},
			{AnswerVariantID: nullID(v2)},
		},
	}
	names := map[uuid.NullUUID]string{
		nullID(v1): "Суббота",
		nullID(v2): "Воскресенье",
	}
	value, ok := FieldAnswerText(field, forms.FieldFills{fill}, names)
	if !ok {
		t.Fatal("ожидали заполненное поле")
	}
	if value != "Суббота; Воскресенье" {
		t.Errorf("набор: получили %q", value)
	}
}

// FieldAnswerText — незаполненное поле отдаёт ok=false (строка в ответе не нужна).
func TestFieldAnswerText_Missing(t *testing.T) {
	field := newField(uuid.New(), "Поле", "field", "text")
	value, ok := FieldAnswerText(field, forms.FieldFills{}, nil)
	if ok || value != "" {
		t.Errorf("ожидали пусто (ok=false), получили value=%q ok=%v", value, ok)
	}
}

// fillText — boolean true/false → «Да»/«Нет» (правка владельца 05.12.2026).
func TestFillText_Boolean(t *testing.T) {
	field := newField(uuid.New(), "Согласие", "consent", "boolean")
	cases := map[string]string{
		"true": "Да",
		"false": "Нет",
		"TRUE": "Да",
		"": "",
	}
	for raw, want := range cases {
		fill := &forms.FieldFill{FieldID: field.ID, ValueString: raw}
		got, _ := FieldAnswerText(field, forms.FieldFills{fill}, nil)
		if got != want {
			t.Errorf("boolean %q: ожидали %q, получили %q", raw, want, got)
		}
	}
}
