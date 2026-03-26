package geoid

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestUUID_String проверяет строковое представление UUID.
// TestUUID_String checks the string representation of the UUID.
// TestUUID_String UUID-тің жолдық көрінісін тексереді.
func TestUUID_String(t *testing.T) {
	u := UUID{
		0x01, 0x02, 0x03, 0x04, // 0-3
		0x05, 0x06, // 4-5
		0x8f, 0x07, // 6-7 (ver 8)
		0xbf, 0x08, // 8-9 (var RFC)
		0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, // 10-15
	}

	expected := "01020304-0506-8f07-bf08-0a0b0c0d0e0f"
	require.Equal(t, expected, u.String(), "String format mismatch / Формат строки не совпадает / Жол пішімі сәйкес келмейді")
}

// TestUUID_IsValidV8 проверяет валидацию версии 8 и варианта RFC.
// TestUUID_IsValidV8 checks the validation of version 8 and RFC variant.
// TestUUID_IsValidV8 8-нұсқа мен RFC нұсқасының валидациясын тексереді.
func TestUUID_IsValidV8(t *testing.T) {
	// Валидный UUID v8 / Valid UUID v8 / Жарамды UUID v8
	valid := UUID{}
	valid[6] = 0x80 // Binary 1000xxxx (Ver 8)
	valid[8] = 0x80 // Binary 10xxxxxx (Var RFC)
	require.True(t, valid.IsValidV8(), "Should be valid / Должен быть валидным / Жарамды болуы керек")

	// Неверная версия / Invalid version / Қате нұсқа
	invalidVer := UUID{}
	invalidVer[6] = 0x70
	invalidVer[8] = 0x80
	require.False(t, invalidVer.IsValidV8(), "Should be invalid version / Должна быть неверная версия / Нұсқасы қате болуы керек")

	// Неверный вариант / Invalid variant / Қате нұсқа (variant)
	invalidVar := UUID{}
	invalidVar[6] = 0x80
	invalidVar[8] = 0x40
	require.False(t, invalidVar.IsValidV8(), "Should be invalid variant / Должен быть неверный вариант / Варианты қате болуы керек")
}

// TestParseUUID проверяет корректность разбора байтов UUID v8.
// TestParseUUID checks the correctness of parsing UUID v8 bytes.
// TestParseUUID UUID v8 байттарын талдаудың дұрыстығын тексереді.
func TestParseUUID(t *testing.T) {
	// Подготовка данных / Data preparation / Мәліметтерді дайындау
	// prefix: 0xAA, globalID: 0xBB, writerID: 0xCC
	// payload (TS + Counter): 0x000000000001
	in := []byte{
		0xAA, 0x00, 0x00, 0x00, 0x00, 0x00, // custom_a
		0x80,                               // byte 6: Ver 8
		0xBB,                               // byte 7: GlobalID
		0x80,                               // byte 8: Var RFC
		0xCC,                               // byte 9: WriterID
		0x00, 0x00, 0x00, 0x00, 0x00, 0x01, // bytes 10-15: Payload
	}

	p, g, w, ts, cnt, ok := ParseUUID(in)

	require.True(t, ok, "Parse should succeed / Парсинг должен быть успешным / Талдау сәтті өтуі керек")
	require.Equal(t, uint64(0xAA), p, "Prefix mismatch / Префикс не совпадает / Префикс сәйкес келмейді")
	require.Equal(t, uint64(0xBB), g, "GlobalID mismatch / GlobalID не совпадает / GlobalID сәйкес келмейді")
	require.Equal(t, uint64(0xCC), w, "WriterID mismatch / WriterID не совпадает / WriterID сәйкес келмейді")

	// Проверка payload (18 бит на счетчик, остальное на время)
	// Checking payload (18 bits for counter, the rest for timestamp)
	// Payload-ты тексеру (есептегішке 18 бит, қалғаны уақытқа)
	require.Equal(t, uint64(1), cnt, "Counter mismatch / Счетчик не совпадает / Есептегіш сәйкес келмейді")
	require.Equal(t, uint64(0), ts, "Timestamp mismatch / Время не совпадает / Уақыт сәйкес келмейді")
}

// TestParseUUID_InvalidLength проверяет обработку входных данных неверной длины.
// TestParseUUID_InvalidLength checks handling of input data with invalid length.
// TestParseUUID_InvalidLength ұзындығы қате кіріс мәліметтерін өңдеуді тексереді.
func TestParseUUID_InvalidLength(t *testing.T) {
	_, _, _, _, _, ok := ParseUUID([]byte{0x01, 0x02})
	require.False(t, ok, "Should fail on short input / Должен упасть на коротких данных / Қысқа мәліметтерде қате беруі керек")
}
