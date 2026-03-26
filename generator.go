package geoid

import (
	"sync/atomic"
)

// Generator представляет собой интерфейс для создания уникальных идентификаторов.
// Он поддерживает генерацию как 64-битных ID, так и 128-битных UUID v8.
//
// Generator is an interface for creating unique identifiers.
// It supports both 64-bit ID and 128-bit UUID v8 generation.
//
// Generator — бірегей идентификаторларды жасауға арналған интерфейс.
// Ол 64 биттік ID және 128 биттік UUID v8 генерациясын қолдайды.
type Generator interface {
	// SetPrefix устанавливает 8-битный префикс (используется только в UUIDv8).
	// SetPrefix sets an 8-bit prefix (used only in UUIDv8).
	// SetPrefix 8 биттік префиксті орнатады (тек UUIDv8-де қолданылады).
	SetPrefix(value uint64)

	// Prefix возвращает текущее значение префикса.
	// Prefix returns the current prefix value.
	// Prefix ағымдағы префикс мәнін қайтарады.
	Prefix() uint64

	// SetGlobalID устанавливает глобальный идентификатор (регион/сеть, 8 бит).
	// SetGlobalID sets the global identifier (region/network, 8 bits).
	// SetGlobalID жаһандық идентификаторды орнатады (аймақ/желі, 8 бит).
	SetGlobalID(value uint64)

	// GlobalID возвращает текущий глобальный идентификатор.
	// GlobalID returns the current global identifier.
	// GlobalID ағымдағы жаһандық идентификаторды қайтарады.
	GlobalID() uint64

	// SetWriterID устанавливает идентификатор пишущего узла (инстанса, 8 бит).
	// SetWriterID sets the writer node identifier (instance, 8 bits).
	// SetWriterID жазушы тораптың идентификаторын орнатады (инстанс, 8 бит).
	SetWriterID(value uint64)

	// WriterID возвращает текущий идентификатор узла.
	// WriterID returns the current writer ID.
	// WriterID тораптың ағымдағы идентификаторын қайтарады.
	WriterID() uint64

	// ID генерирует атомарный 64-битный идентификатор:
	// [63:56] GlobalID, [55:48] WriterID, [47:18] Timestamp, [17:00] Counter.
	//
	// ID generates an atomic 64-bit identifier:
	// [63:56] GlobalID, [55:48] WriterID, [47:18] Timestamp, [17:00] Counter.
	//
	// ID атомдық 64 биттік идентификаторды генерациялайды:
	// [63:56] GlobalID, [55:48] WriterID, [47:18] Timestamp, [17:00] Counter.
	ID() uint64

	// UUIDv8 генерирует 128-битный идентификатор, совместимый с RFC 9562.
	// Включает префикс, версию 8, вариант RFC и упакованный ID.
	//
	// UUIDv8 generates a 128-bit identifier compliant with RFC 9562.
	// Includes prefix, version 8, RFC variant, and the packed ID.
	//
	// UUIDv8 RFC 9562 стандартына сәйкес 128 биттік идентификаторды генерациялайды.
	// Оған префикс, 8-нұсқа, RFC нұсқасы және жинақталған ID кіреді.
	UUIDv8() UUID
}

// generatorImpl представляет собой независимый объект для генерации ID.
// generatorImpl represents an independent object for ID generation.
// generatorImpl — ID генерациялауға арналған тәуелсіз нысан.
type generatorImpl struct {
	prefix   atomic.Uint64
	globalID atomic.Uint64
	writerID atomic.Uint64
	counter  atomic.Uint64
}

// NewGenerator создает и инициализирует новый экземпляр генератора.
// NewGenerator creates and initializes a new generator instance.
// NewGenerator генератордың жаңа данасын жасап, инициализациялайды.
func NewGenerator(prefix, globalID, writerID uint64) Generator {
	g := &generatorImpl{}
	g.SetGlobalID(globalID)
	g.SetWriterID(writerID)
	g.SetPrefix(prefix)
	// Инициализация math.MaxUint64 гарантирует, что первый ID получит счетчик 0.
	// Initializing with math.MaxUint64 ensures the first ID gets counter 0.
	// math.MaxUint64 мәнімен инициализациялау алғашқы ID-дің 0 есептегішін алуына кепілдік береді.
	g.counter.Store(1<<64 - 1)
	return g
}

// SetPrefix устанавливает строковый префикс для генератора.
// SetPrefix sets the string prefix for the generator.
// SetPrefix генератор үшін жолдық префиксті орнатады.
func (g *generatorImpl) SetPrefix(value uint64) {
	g.prefix.Store(value & 0xFF)
}

// Prefix возвращает текущий строковый префикс.
// Prefix returns the current string prefix.
// Prefix ағымдағы жолдық префиксті қайтарады.
func (g *generatorImpl) Prefix() uint64 {
	return g.prefix.Load()
}

// SetGlobalID устанавливает префикс (8 бит через 0xFF).
// SetGlobalID sets the global prefix (8 bits via 0xFF).
// SetGlobalID жаһандық префиксті орнатады (0xFF арқылы 8 бит).
func (g *generatorImpl) SetGlobalID(value uint64) {
	g.globalID.Store(value & 0xFF)
}

// GlobalID возвращает текущий глобальный префикс.
// GlobalID returns the current global prefix.
// GlobalID ағымдағы жаһандық префиксті қайтарады.
func (g *generatorImpl) GlobalID() uint64 {
	return g.globalID.Load()
}

// SetWriterID устанавливает ID узла (8 бит через 0xFF).
// SetWriterID sets the node ID (8 bits via 0xFF).
// SetWriterID торап ID-ін орнатады (0xFF арқылы 8 бит).
func (g *generatorImpl) SetWriterID(value uint64) {
	g.writerID.Store(value & 0xFF)
}

// WriterID возвращает текущий ID узла.
// WriterID returns the current node ID.
// WriterID ағымдағы торап ID-ін қайтарады.
func (g *generatorImpl) WriterID() uint64 {
	return g.writerID.Load()
}

// ID генерирует уникальный 64-битный идентификатор с использованием следующей битовой маски:
// [63:56] GlobalID (8 бит), [55:48] WriterID (8 бит), [47:18] Timestamp (30 бит), [17:00] Counter (18 бит).
//
// ID generates a unique 64-bit identifier using the following bitmask:
// [63:56] GlobalID (8 bits), [55:48] WriterID (8 bits), [47:18] Timestamp (30 bits), [17:00] Counter (18 bits).
//
// ID келесі биттік масканы қолдана отырып, бірегей 64 биттік идентификаторды генерациялайды:
// [63:56] GlobalID (8 бит), [55:48] WriterID (8 бит), [47:18] Timestamp (30 бит), [17:00] Counter (18 бит).
func (g *generatorImpl) ID() uint64 {
	return (g.globalID.Load() << 56) |
		(g.writerID.Load() << 48) |
		((lastObservedTimestamp.Load() & 0x3FFFFFFF) << 18) |
		(g.counter.Add(1) & 0x3FFFF)
}

// UUIDv8 генерирует 128-битный идентификатор согласно внутренней структуре.
// UUIDv8 generates a 128-bit identifier according to the internal structure.
// UUIDv8 ішкі құрылымға сәйкес 128 биттік идентификаторды генерациялайды.
func (g *generatorImpl) UUIDv8() UUID {
	idValue := g.ID()

	return UUID{
		0:  byte(g.prefix.Load()), // Prefix / Префикс / Префикс
		1:  0,                     // Padding / Пусто / Бос орын
		2:  0,                     // Padding / Пусто / Бос орын
		3:  0,                     // Padding / Пусто / Бос орын
		4:  0,                     // Padding / Пусто / Бос орын
		5:  0,                     // Padding / Пусто / Бос орын
		6:  0x8F,                  // UUID v8 (High 4 bits: 1000)
		7:  byte(idValue >> 56),   // GlobalID
		8:  0xBF,                  // RFC Variant (High 2 bits: 10)
		9:  byte(idValue >> 48),   // WriterID
		10: byte(idValue >> 40),   // Timestamp + Counter (48 bits start)
		11: byte(idValue >> 32),
		12: byte(idValue >> 24),
		13: byte(idValue >> 16),
		14: byte(idValue >> 8),
		15: byte(idValue), // Timestamp + Counter (48 bits end)
	}
}
