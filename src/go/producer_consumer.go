package main

import (
	"log"
	"sync"
	"time"
)

const (
	bufferCapacity = 3
	producerCount  = 2
	consumerCount  = 2
	itemsPerMaker  = 4
)

type item struct {
	producer int
	number   int
}

func runProducerConsumer(logger *log.Logger) {
	logger.Println("=== Produtor e consumidor ===")
	buffer := make(chan item, bufferCapacity)

	var producers sync.WaitGroup
	var consumers sync.WaitGroup

	for id := 1; id <= consumerCount; id++ {
		consumers.Add(1)
		go func(id int) {
			defer consumers.Done()
			for produced := range buffer {
				logger.Printf("[Consumidor %d] consumiu item %d do produtor %d (buffer: %d/%d)",
					id, produced.number, produced.producer, len(buffer), cap(buffer))
				time.Sleep(shortPause(id, produced.number))
			}
		}(id)
	}

	for id := 1; id <= producerCount; id++ {
		producers.Add(1)
		go func(id int) {
			defer producers.Done()
			for number := 1; number <= itemsPerMaker; number++ {
				produced := item{producer: id, number: number}
				buffer <- produced
				logger.Printf("[Produtor %d] produziu item %d (buffer: %d/%d)",
					id, number, len(buffer), cap(buffer))
				time.Sleep(shortPause(id, number))
			}
		}(id)
	}

	producers.Wait()
	close(buffer)
	consumers.Wait()
	logger.Println("Produtor e consumidor encerrado.")
}
