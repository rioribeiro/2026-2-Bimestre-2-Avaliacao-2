package main

import (
	"log"
	"sync"
	"time"
)

const (
	readerCount     = 4
	writerCount     = 2
	readsPerReader  = 3
	writesPerWriter = 2
)

func runReadersWriters(logger *log.Logger) {
	logger.Println("=== Leitor e escritor ===")
	var access sync.RWMutex
	sharedValue := 0
	var workers sync.WaitGroup

	for id := 1; id <= readerCount; id++ {
		workers.Add(1)
		go func(id int) {
			defer workers.Done()
			for attempt := 1; attempt <= readsPerReader; attempt++ {
				access.RLock()
				value := sharedValue
				logger.Printf("[Leitor %d] leu valor %d (%d/%d)", id, value, attempt, readsPerReader)
				time.Sleep(shortPause(id, attempt))
				access.RUnlock()
			}
		}(id)
	}

	for id := 1; id <= writerCount; id++ {
		workers.Add(1)
		go func(id int) {
			defer workers.Done()
			for attempt := 1; attempt <= writesPerWriter; attempt++ {
				access.Lock()
				sharedValue++
				logger.Printf("[Escritor %d] gravou valor %d (%d/%d)", id, sharedValue, attempt, writesPerWriter)
				time.Sleep(shortPause(id, attempt))
				access.Unlock()
			}
		}(id)
	}

	workers.Wait()
	logger.Printf("Leitor e escritor encerrado. Valor final: %d.", sharedValue)
}
