package models

import (
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type ValueType struct {
	bun.BaseModel `bun:"value_types,alias:value_types"`
	ID            uuid.NullUUID `bun:"id,pk,type:uuid,default:uuid_generate_v4()" json:"id" `
	Name          string        `json:"name"`
}

type ValueTypes []*ValueType

func (item *ValueType) IsString() bool {
	return item.Name == "string"
}

func (item *ValueType) IsText() bool {
	return item.Name == "text"
}

func (item *ValueType) IsNumber() bool {
	return item.Name == "number"
}

func (item *ValueType) IsDate() bool {
	return item.Name == "date"
}

func (item *ValueType) IsSet() bool {
	return item.Name == "set"
}

func (item *ValueType) IsRadio() bool {
	return item.Name == "radio"
}

// IsBoolean — чекбокс/тумблер (согласие на обработку ПДн и т.п.).
// Хранится строкой "true"/"false" (см. fill.setString). В отчётах/ответах
// показывается как «Да»/«Нет», а не сырыми true/false (правка владельца).
func (item *ValueType) IsBoolean() bool {
	return item.Name == "boolean"
}
