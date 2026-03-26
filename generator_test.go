package geoid

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestGenerator_New_And_Getters проверяет инициализацию и получение значений через геттеры.
// TestGenerator_New_And_Getters checks initialization and retrieving values via getters.
// TestGenerator_New_And_Getters инициализацияны және геттерлер арқылы мәндерді алуды тексереді.
func TestGenerator_New_And_Getters(t *testing.T) {
	p, g, w := uint64(0xAA), uint64(0xBB), uint64(0xCC)
	gen := NewGenerator(p, g, w)

	require.Equal(t, p, gen.Prefix(), "Prefix mismatch / Префикс не совпадает / Префикс сәйкес келмейді")
	require.Equal(t, g, gen.GlobalID(), "GlobalID mismatch / GlobalID не совпадает / GlobalID сәйкес келмейді")
	require.Equal(t, w, gen.WriterID(), "WriterID mismatch / WriterID не совпадает / WriterID сәйкес келмейді")
}

// TestGenerator_Setters проверяет корректность обновления полей и применение маски 0xFF.
// TestGenerator_Setters checks the correctness of updating fields and applying the 0xFF mask.
// TestGenerator_Setters өрістердің дұрыс жаңартылуын және 0xFF маскасының қолданылуын тексереді.
func TestGenerator_Setters(t *testing.T) {
	gen := NewGenerator(0, 0, 0)

	// Проверка маски 0xFF (значение 0x1FF должно превратиться в 0xFF)
	// Check 0xFF mask (0x1FF value should become 0xFF)
	// 0xFF маскасын тексеру (0x1FF мәні 0xFF-ке айналуы керек)
	gen.SetPrefix(0x1FF)
	require.Equal(t, uint64(0xFF), gen.Prefix())

	gen.SetGlobalID(0x2FF)
	require.Equal(t, uint64(0xFF), gen.GlobalID())

	gen.SetWriterID(0x3FF)
	require.Equal(t, uint64(0xFF), gen.WriterID())
}

// TestGenerator_ID_BitLayout проверяет битовую структуру сгенерированного 64-битного ID.
// TestGenerator_ID_BitLayout checks the bit structure of the generated 64-bit ID.
// TestGenerator_ID_BitLayout жасалған 64 биттік ID-дің биттік құрылымын тексереді.
func TestGenerator_ID_BitLayout(t *testing.T) {
	gID, wID := uint64(0x01), uint64(0x02)
	gen := NewGenerator(0, gID, wID)

	id := gen.ID()

	// GlobalID [63:56]
	require.Equal(t, gID, id>>56, "GlobalID bit shift error")
	// WriterID [55:48]
	require.Equal(t, wID, (id>>48)&0xFF, "WriterID bit shift error")
	// Counter [17:0] - первый ID должен иметь счетчик 0 (Add(1) к MaxUint64 дает 0)
	// Counter [17:0] - first ID should have counter 0 (Add(1) to MaxUint64 yields 0)
	// Есептегіш [17:0] - бірінші ID-дің есептегіші 0 болуы керек
	require.Equal(t, uint64(0), id&0x3FFFF, "Counter initial value error")
}

// TestGenerator_UUIDv8_Structure проверяет упаковку ID в структуру UUIDv8.
// TestGenerator_UUIDv8_Structure checks the packing of the ID into the UUIDv8 structure.
// TestGenerator_UUIDv8_Structure ID-дің UUIDv8 құрылымына буып-түйілуін тексереді.
func TestGenerator_UUIDv8_Structure(t *testing.T) {
	prefix := uint64(0x7F)
	gen := NewGenerator(prefix, 0x11, 0x22)
	u := gen.UUIDv8()

	require.Equal(t, byte(prefix), u[0], "Prefix byte [0] mismatch")
	require.Equal(t, byte(0x8F), u[6], "Version byte [6] mismatch (should be 0x8F)")
	require.Equal(t, byte(0xBF), u[8], "Variant byte [8] mismatch (should be 0xBF)")
	require.Equal(t, byte(0x11), u[7], "GlobalID byte [7] mismatch")
	require.Equal(t, byte(0x22), u[9], "WriterID byte [9] mismatch")
}

// TestGenerator_Concurrency2 проверяет атомарность и отсутствие дубликатов в многопоточной среде.
// TestGenerator_Concurrency2 checks atomicity and absence of duplicates in a multi-threaded environment.
// TestGenerator_Concurrency2 көп ағынды ортада атомарлықты және дубликаттардың болмауын тексереді.
func TestGenerator_Concurrenc2(t *testing.T) {
	gen := NewGenerator(1, 1, 1)
	const workers = 1 << 8                   // 256
	const idsPerWorker = (1 << 18) / workers // 1024
	const iter = 4
	var wg sync.WaitGroup
	mu := sync.Mutex{}
	generatedIDs := make(map[uint64]bool)

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for i := 0; i < iter; i++ {
				for j := 0; j < idsPerWorker; j++ {
					id := gen.ID()
					mu.Lock()
					if generatedIDs[id] {
						t.Errorf("Duplicate ID detected: %d", id)
					}
					generatedIDs[id] = true
					mu.Unlock()
				}

				time.Sleep(time.Second)
			}
		}()
	}
	wg.Wait()

	require.Equal(t, workers*idsPerWorker*iter, len(generatedIDs), "Some IDs were lost or duplicated")
}
