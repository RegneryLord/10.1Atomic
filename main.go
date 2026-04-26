// — Создайте целочисленную переменную, обозначающую количество голосов за определённого кандидата на выборах в школьные старосты
// — Создайте при помощи конкурентной работы с этой переменной гонку данных
// — Зафиксируйте конкретное влияние гонки данных на итоговый результат
// — Решите гонку данных каждым из известных вам способов
// — Зафиксируйте отсутствие гонки данных

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var voice atomic.Int64 //Атомарная целочисленная переменная для голосов 

func main() {
	wg := &sync.WaitGroup{}
	wg.Add(6)

	go voiceOfSchool(wg)
	go voiceOfSchool(wg)
	go voiceOfSchool(wg)
	go voiceOfSchool(wg)
	go voiceOfSchool(wg)
	go voiceOfSchool(wg)

	
	

	wg.Wait() // ждём, пока все горутины завершатся
	fmt.Println("Итоговый результат должен быть 6000, но он равен:", voice.Load())//Вывод атомарного целочисленного значения
}

func voiceOfSchool(wg *sync.WaitGroup) {
	defer wg.Done()
	
	for i := 1; i <= 1000; i++ {
		voice.Add(1)
	}
}
