package main

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

func TestDiningPhilosophersFinishEveryMeal(t *testing.T) {
	var output bytes.Buffer
	runDiningPhilosophers(log.New(&output, "", 0))

	if got, want := strings.Count(output.String(), "terminou de comer"), philosopherCount*mealCount; got != want {
		t.Fatalf("refeições concluídas = %d; esperado %d", got, want)
	}
}

func TestProducerConsumerProcessEveryItem(t *testing.T) {
	var output bytes.Buffer
	runProducerConsumer(log.New(&output, "", 0))

	if got, want := strings.Count(output.String(), "consumiu item"), producerCount*itemsPerMaker; got != want {
		t.Fatalf("itens consumidos = %d; esperado %d", got, want)
	}
}

func TestReadersWritersFinishAllOperations(t *testing.T) {
	var output bytes.Buffer
	runReadersWriters(log.New(&output, "", 0))
	result := output.String()

	if got, want := strings.Count(result, " leu valor "), readerCount*readsPerReader; got != want {
		t.Fatalf("leituras concluídas = %d; esperado %d", got, want)
	}
	if got, want := strings.Count(result, " gravou valor "), writerCount*writesPerWriter; got != want {
		t.Fatalf("escritas concluídas = %d; esperado %d", got, want)
	}
	if !strings.Contains(result, "Valor final: 4.") {
		t.Fatalf("valor final inesperado:\n%s", result)
	}
}

func TestSleepingBarberServesOrRejectsEveryCustomer(t *testing.T) {
	var output bytes.Buffer
	runSleepingBarber(log.New(&output, "", 0))
	result := output.String()

	served := strings.Count(result, "terminou o corte do cliente")
	rejected := strings.Count(result, "sala cheia; foi embora")
	if got := served + rejected; got != customerCount {
		t.Fatalf("clientes atendidos ou recusados = %d; esperado %d\n%s", got, customerCount, result)
	}
}
