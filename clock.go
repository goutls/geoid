package geoid

import (
	"sync/atomic"
	"time"
)

// updaterFunc определяет сигнатуру функции для обновления временной метки.
// updaterFunc defines the signature for the timestamp update function.
// updaterFunc уақыт белгісін жаңарту функциясының сигнатурасын анықтайды.
type updaterFunc func(targetTimestampAddress *atomic.Uint64)

// TimestampUpdater хранит указатель на текущую функцию обновления.
// Использование atomic.Pointer позволяет безопасно менять логику обновления во время работы.
//
// TimestampUpdater holds a pointer to the current update function.
// Using atomic.Pointer allows safely swapping update logic at runtime.
//
// TimestampUpdater ағымдағы жаңарту функциясына сілтеме жасайды.
// atomic.Pointer пайдалану жұмыс кезінде жаңарту логикасын қауіпсіз өзгертуге мүмкіндік береді.
var TimestampUpdater atomic.Pointer[updaterFunc]

// synchronizeTimestamp записывает текущее Unix-время UTC в указанный адрес.
// synchronizeTimestamp stores the current Unix UTC timestamp into the target address.
// synchronizeTimestamp ағымдағы Unix UTC уақытын көрсетілген мекенжайға жазады.
func synchronizeTimestamp(targetTimestampAddress *atomic.Uint64) {
	targetTimestampAddress.Store(uint64(time.Now().UTC().Unix()))
}

// lastObservedTimestamp — кешированное значение последней секунды Unix-времени.
// lastObservedTimestamp is the cached value of the most recent Unix second.
// lastObservedTimestamp — Unix уақытының соңғы секундының кэштелген мәні.
var lastObservedTimestamp atomic.Uint64

func init() {
	// Инициализируем указатель стандартной функцией.
	// Initialize the pointer with the default function.
	// Көрсеткішті стандартты функциямен инициализациялаймыз.
	defaultUpdater := updaterFunc(synchronizeTimestamp)
	TimestampUpdater.Store(&defaultUpdater)

	synchronizeTimestamp(&lastObservedTimestamp)

	go func() {
		updateTicker := time.NewTicker(time.Second)
		defer updateTicker.Stop()

		for range updateTicker.C {
			// Безопасно загружаем функцию и вызываем её, если она установлена.
			// Safely load the function and call it if it is set.
			// Функцияны қауіпсіз жүктеп, егер ол орнатылған болса, оны шақырамыз.
			if updateTask := TimestampUpdater.Load(); updateTask != nil {
				(*updateTask)(&lastObservedTimestamp)
			}
		}
	}()
}
