package geoid

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestGenerator_New проверяет корректность создания генератора и геттеров.
// TestGenerator_New checks the correctness of generator creation and its getters.
// TestGenerator_New генератордың жасалуын және оның геттерлерінің дұрыстығын тексереді.
func TestGenerator_New(t *testing.T) {
	p, g, w := uint64(0xAA), uint64(0xBB), uint64(0xCC)
	gen := NewGenerator(p, g, w)

	require.Equal(t, p, gen.Prefix())
	require.Equal(t, g, gen.GlobalID())
	require.Equal(t, w, gen.WriterID())
}

// TestGenerator_ID_Structure проверяет побитовую упаковку в 64-битном ID.
// TestGenerator_ID_Structure verifies bitwise packing in a 64-bit ID.
// TestGenerator_ID_Structure 64 биттік ID-дегі биттік буып-түюді тексереді.
func TestGenerator_ID_Structure(t *testing.T) {
	gen := NewGenerator(0, 0x01, 0x02)
	id := gen.ID()

	// GlobalID [63:56]
	require.Equal(t, uint64(0x01), id>>56, "GlobalID packing error")
	// WriterID [55:48]
	require.Equal(t, uint64(0x02), (id>>48)&0xFF, "WriterID packing error")
}

// TestGenerator_UUIDv8_Fields проверяет соответствие полей UUIDv8 вашим константам и RFC.
// TestGenerator_UUIDv8_Fields verifies UUIDv8 fields against your constants and RFC.
// TestGenerator_UUIDv8_Fields UUIDv8 өрістерінің константаларға және RFC-ге сәйкестігін тексереді.
func TestGenerator_UUIDv8_Fields(t *testing.T) {
	prefix := uint64(0xDE)
	gen := NewGenerator(prefix, 0x01, 0x02)
	u := gen.UUIDv8()

	require.True(t, u.IsValidV8(), "Should be valid V8")
	require.Equal(t, byte(prefix), u[0], "Prefix byte mismatch")
	require.Equal(t, byte(0x8F), u[6], "Version byte mismatch")
	require.Equal(t, byte(0xBF), u[8], "Variant byte mismatch")
}

// TestGenerator_Concurrency проверяет отсутствие коллизий при одновременной генерации.
// TestGenerator_Concurrency verifies the absence of collisions during concurrent generation.
// TestGenerator_Concurrency бір мезгілде генерациялау кезінде коллизиялардың болмауын тексереді.
func TestGenerator_Concurrency(t *testing.T) {
	gen := NewGenerator(1, 1, 1)
	count := 1_000
	results := make(chan UUID, count)

	for i := 0; i < count; i++ {
		go func() { results <- gen.UUIDv8() }()
	}

	unique := make(map[UUID]bool)
	for i := 0; i < count; i++ {
		u := <-results
		require.False(t, unique[u], "Duplicate UUID detected: %s", u.String())
		unique[u] = true
	}
}
