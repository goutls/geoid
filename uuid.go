package geoid

import "fmt"

/*
UUID v8 Byte Layout (RFC 9562) / Спецификация байтов UUID v8 (RFC 9562) / UUID v8 байттық құрылымы (RFC 9562):
---------------------------------------------------------------------------------
Byte/Байт | Bit 7 | Bit 6 | Bit 5 | Bit 4 | Bit 3 | Bit 2 | Bit 1 | Bit 0 | Field
---------------------------------------------------------------------------------
   0-5    |               custom_a (48 bits) / (48 бит)                | Prefix
          |               Префикс (первые 6 байт)                      | Префикс
          |               Префикс (алғашқы 6 байт)                     |
---------------------------------------------------------------------------------
    6     |  1      0       0       0     |    custom_a (4 bits/бит)   | Ver/Pre
          |  Версия 8 (High 4 bits)       |    Префикс (Low 4 bits)    | Вер/Пре
          |  8-нұсқа (жоғарғы 4 бит)      |    Префикс (төменгі 4 бит)   | Вер/Пре
---------------------------------------------------------------------------------
    7     |               custom_a (8 bits) / (8 бит)                  | Prefix
          |               Префикс (последний байт)                     | Префикс
          |               Префикс (соңғы байт)                         |
---------------------------------------------------------------------------------
    8     |  1      0     |            custom_b (6 bits/бит)           | Var/ID
          |  Вариант RFC  |            Динам. ID (начало)              | Вар/ID
          |  RFC нұсқасы  |            Динам. ID (басы)                | Вар/ID
---------------------------------------------------------------------------------
   9-15   |               custom_b (56 bits) / (56 бит)                | Dyn ID
          |               Динамический ID (остаток)                    | Динам. ID
          |               Динамикалық ID (қалдығы)                     |
---------------------------------------------------------------------------------
*/

// UUID представляет собой 128-битный идентификатор (16 байт).
// UUID represents a 128-bit identifier (16 bytes).
// UUID 128 биттік идентификаторды білдіреді (16 байт).
//
// Layout / Структура / Құрылымы:
// [0]     - Prefix / Префикс / Префикс
// [1:5]   - Padding (0x00) / Пусто / Бос орын
// [6]     - Version 8 (0x8F) / Версия 8 / 8-нұсқа
// [7]     - GlobalID (idValue [63:56]) / Глобальный ID / Глобалдық ID
// [8]     - Variant RFC (0xBF) / Вариант RFC / RFC нұсқасы
// [9]     - WriterID (idValue [55:48]) / ID писателя / Жазушы ID-і
// [10:15] - Timestamp + Counter (idValue [47:0]) / Время + Счетчик / Уақыт + Есептегіш
type UUID [16]byte

// String возвращает строковое представление UUID в стандартном формате.
// String returns the standard string representation of the UUID.
// String UUID-тің стандартты форматтағы жолдық көрінісін қайтарады.
func (u UUID) String() string {
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		u[0:4], u[4:6], u[6:8], u[8:10], u[10:])
}

// IsValidV8 проверяет, соответствует ли UUID версии 8 и варианту RFC.
// IsValidV8 checks if the UUID matches version 8 and RFC variant.
// IsValidV8 UUID-тің 8-нұсқаға және RFC нұсқасына сәйкестігін тексереді.
func (u UUID) IsValidV8() bool {
	return (u[6]&0xF0 == 0x80) && (u[8]&0xC0 == 0x80)
}

// ParseUUID раскладывает срез байтов на составляющие части UUID v8.
// ParseUUID decomposes a byte slice into UUID v8 constituent parts.
// ParseUUID байттар кесіндісін UUID v8 құрамдас бөліктеріне жіктейді.
func ParseUUID(in []byte) (prefix, globalID, writerID, timestamp, counter uint64, ok bool) {
	// Проверка длины и соответствия стандарту v8 (RFC 9562)
	// Check length and compliance with v8 standard (RFC 9562)
	// Ұзындығын және v8 стандартына (RFC 9562) сәйкестігін тексеру
	if len(in) != 16 || (in[6]&0xF0 != 0x80) || (in[8]&0xC0 != 0x80) {
		return 0, 0, 0, 0, 0, false
	}

	prefix = uint64(in[0])   // [0] Prefix / Префикс / Префикс
	globalID = uint64(in[7]) // [7] GlobalID (bits 63:56) / Глобальный ID / Глобалдық ID
	writerID = uint64(in[9]) // [9] WriterID (bits 55:48) / ID писателя / Жазушы ID-і

	// Восстановление 48-битного блока времени и счетчика (байты 10-15)
	// Restore 48-bit block of time and counter (bytes 10-15)
	// Уақыт пен есептегіштің 48 биттік блогын қалпына келтіру (10-15 байттар)
	payload := uint64(in[10])<<40 | uint64(in[11])<<32 | uint64(in[12])<<24 |
		uint64(in[13])<<16 | uint64(in[14])<<8 | uint64(in[15])

	// Распиливаем payload согласно маскам из метода ID()
	// Split payload according to ID() method masks
	// Payload-ты ID() әдісіндегі маскаларға сәйкес бөлу
	timestamp = (payload >> 18) & 0x3FFFFFFF // 30 bits / бит
	counter = payload & 0x3FFFF              // 18 bits / бит

	return prefix, globalID, writerID, timestamp, counter, true
}
