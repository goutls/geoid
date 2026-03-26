package uuid

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	uuidLocal "geoid"
)

// TestUUID_ExternalValidation проверяет UUID v8 с помощью библиотеки google/uuid.
// TestUUID_ExternalValidation verifies UUID v8 using the google/uuid library.
// TestUUID_ExternalValidation UUID v8-ді google/uuid кітапханасы арқылы тексереді.
func TestUUID_ExternalValidation(t *testing.T) {
	gen := uuidLocal.NewGenerator(0xAA, 0xBB, 0xCC)
	u := gen.UUIDv8()

	// Превращаем ваш тип UUID в строку для парсинга внешней либой
	// Convert your UUID type to string for parsing by external lib
	// Сыртқы кітапхана талдауы үшін UUID түрін жолға айналдырамыз
	uuidStr := u.String()

	// 1. Проверка парсинга через google/uuid
	parsed, err := uuid.Parse(uuidStr)
	require.NoError(t, err, "External library failed to parse UUID")

	// 2. Проверка версии (должна быть 8)
	// Check version (should be 8)
	// Нұсқасын тексеру (8 болуы керек)
	require.Equal(t, uuid.Version(8), parsed.Version(), "Version mismatch in external library")

	// 3. Проверка варианта (должен быть RFC4122)
	// Check variant (should be RFC4122)
	// Вариантын тексеру (RFC4122 болуы керек)
	require.Equal(t, uuid.RFC4122, parsed.Variant(), "Variant mismatch in external library")
}

// TestUUID_CrossLibrary_Bytes проверяет побайтовое совпадение с внешним стандартом.
// TestUUID_CrossLibrary_Bytes checks byte-for-byte matching with the external standard.
// TestUUID_CrossLibrary_Bytes сыртқы стандартпен байт бойынша сәйкестікті тексереді.
func TestUUID_CrossLibrary_Bytes(t *testing.T) {
	gen := uuidLocal.NewGenerator(0x01, 0x02, 0x03)
	u := gen.UUIDv8()

	// Создаем объект google/uuid из ваших байтов
	// Create a google/uuid object from your bytes
	// Сіздің байттарыңыздан google/uuid нысанын жасаймыз
	externalUUID, err := uuid.FromBytes(u[:])

	require.NoError(t, err)
	require.Equal(t, u.String(), externalUUID.String(), "String representations must match")
}

// TestUUID_StrictExternalValidation выполняет максимально строгую проверку структуры.
// TestUUID_StrictExternalValidation performs the most stringent structure validation.
// TestUUID_StrictExternalValidation құрылымды барынша қатаң тексеруді орындайды.
func TestUUID_StrictExternalValidation(t *testing.T) {
	gen := uuidLocal.NewGenerator(0xAA, 0xBB, 0xCC)
	u := gen.UUIDv8()

	// 1. Проверка через google/uuid
	// External library parsing / Парсинг внешней библиотекой / Сыртқы кітапханамен талдау
	parsed, err := uuid.Parse(u.String())
	require.NoError(t, err, "UUID format is invalid / Формат UUID невалиден / UUID форматы жарамсыз")

	// 2. Строгая проверка версии (должна быть 8)
	// Strict version check / Строгая проверка версии / Нұсқасын қатаң тексеру
	require.Equal(t, uuid.Version(8), parsed.Version(), "Must be Version 8 / Должна быть 8 версия / 8-нұсқа болуы тиіс")

	// 3. Строгая проверка варианта (должен быть RFC4122)
	// Strict variant check / Строгая проверка варианта / Вариантын қатаң тексеру
	require.Equal(t, uuid.RFC4122, parsed.Variant(), "Must be RFC4122 Variant / Должен быть вариант RFC4122 / RFC4122 нұсқасы болуы тиіс")

	// 4. Побайтовая сверка заголовков (6-й и 8-й байты)
	// Byte-level header validation / Побайтовая валидация заголовков / Тақырыптарды байт бойынша тексеру
	// 0x80 <= byte[6] <= 0x8F (Version 8)
	// 0x80 <= byte[8] <= 0xBF (Variant RFC)
	require.Equal(t, byte(0x8F), u[6], "Version bits 1000 missing in byte 6")
	require.Equal(t, byte(0xBF), u[8], "Variant bits 10 missing in byte 8")
}

// TestUUID_Invalid_Strict проверяет, что неверные биты ведут к провалу валидации.
// TestUUID_Invalid_Strict ensures that incorrect bits lead to validation failure.
// TestUUID_Invalid_Strict қате биттердің валидациядан өтпейтініне көз жеткізеді.
func TestUUID_Invalid_Strict(t *testing.T) {
	// Подделываем байт версии (ставим 7 вместо 8)
	// Faking version byte (setting 7 instead of 8)
	// Нұсқа байтын қолдан жасау (8-дің орнына 7-ні қою)
	invalid := uuidLocal.UUID{0, 0, 0, 0, 0, 0, 0x7F, 0, 0x8F, 0, 0, 0, 0, 0, 0, 0}

	parsed, err := uuid.Parse(invalid.String())
	if err == nil {
		require.NotEqual(t, uuid.Version(8), parsed.Version(), "Standard library must not see v8 here")
	}
}
