package main

import (
    "fmt"
    "math/rand"
	"sync"
    "time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	
	// проверяем крайние случаи
    if size <= 0 {
        return []int{}
    }
	// условие не выполняется, массив создаётся
	    if size > 100_000_000 { // условный лимит
        return []int{}
    }
	// генератор случайных чисел
    rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
    result := make([]int, size)
    for i := 0; i < size; i++ {
        result[i] = rnd.Intn(1_000_000) // случайные числа до миллиона
    }
    return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
        return 0 // крайний случай: пустой слайс
    }
	// инициализация максимумом первого элемента
    max := data[0]
	// проходим по всем элементам
    for _, v := range data {
        if v > max { // сравнение и обновление максимума
            max = v
        }
    }
    return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
    if len(data) == 0 {
        return 0 // крайний случай: пустой слайс
    }
	
	// если элементов меньше, чем чанков нет смысла делить
    if len(data) < CHUNKS {
        return maximum(data) // просто ищем максимум напрямую
    }
	// определяем размер одного чанка, делим весь массив на 8 частей
    chunkSize := len(data) / CHUNKS
	// создаём слайс для хранения максимумов каждого чанка
    maxValues := make([]int, CHUNKS)
	// синхронизация горутин
    var wg sync.WaitGroup
	
	// запускаем цикл по количеству чанков
    for i := 0; i < CHUNKS; i++ {
		// выявляем границы текущего чанка
        start := i * chunkSize
        end := start + chunkSize
        if i == CHUNKS-1 {
            end = len(data) // последний кусок до конца
        }

        wg.Add(1)
		// запуск горутины для поиска максимума в текущем чанке
        go func(idx, start, end int) {
            defer wg.Done()
			// инициализируем локальный максимум первым элементом чанка
            localMax := data[start]
			// проходим по всем элементам чанка
            for _, v := range data[start:end] {
                if v > localMax {
                    localMax = v
                }
            }
			// записываем результат в массив максимумов
            maxValues[idx] = localMax
        }(i, start, end) // передаём параметры в анонимную функцию
    }

    wg.Wait()
	// возвращаем максимум среди всех локальных максимумов
    return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)
	fmt.Println("Сгенерировано чисел:", len(data))

	// в один поток
    start := time.Now()
    max1 := maximum(data)
    elapsed1 := time.Since(start).Microseconds()
    fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мс.\n", max1, elapsed1)

    // в 8 потоков
    start = time.Now()
    max2 := maxChunks(data)
    elapsed2 := time.Since(start).Microseconds()
    fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мс.\n", max2, elapsed2)
}