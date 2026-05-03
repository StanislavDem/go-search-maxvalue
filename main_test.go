package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	// корректный размер, слайс нужной длины
    size := 10
    data := generateRandomElements(size)
    assert.Equal(t, size, len(data), "слайс должен быть длиной %d", size)
	
    // size = 0, должен вернуть пустой слайс
    data = generateRandomElements(0)
    assert.Equal(t, 0, len(data), "для size=0 должен вернуться пустой слайс")

    // size отрицательный, должен вернуть пустой слайс
    data = generateRandomElements(-5)
    assert.Equal(t, 0, len(data), "для отрицательного size должен вернуться пустой слайс")

    // size больше лимита, должен вернуть пустой слайс
    data = generateRandomElements(100_000_001)
    assert.Equal(t, 0, len(data), "для size > лимита должен вернуться пустой слайс")

    // значения должны быть в диапазоне от 0 до 999_999
    for _, v := range data {
        assert.GreaterOrEqual(t, v, 0)
        assert.Less(t, v, 1_000_000)
    }
}

func TestMaximum(t *testing.T) {
    // пустой слайс, должно вернуть 0
    data := []int{}
    assert.Equal(t, 0, maximum(data), "пустой слайс должен вернуть 0")

    // один элемент, должно вернуть сам элемент
    data = []int{123}
    assert.Equal(t, 123, maximum(data), "максимум из одного элемента должен быть сам элемент")

    // положительные чисела
    data = []int{1, 5, 3, 9, 2}
    assert.Equal(t, 9, maximum(data), "максимум должен быть 9")

    // отрицательные числа
    data = []int{-5, -10, -3}
    assert.Equal(t, -3, maximum(data), "максимум среди отрицательных должен быть -3")

    // все элементы равны
    data = []int{7, 7, 7}
    assert.Equal(t, 7, maximum(data), "максимум должен быть 7")

    // большой массив с разными значениями
    data = []int{100, 999_999, 500_000, 123}
    assert.Equal(t, 999_999, maximum(data), "максимум должен быть 999_999")
}

func TestMaxChunks(t *testing.T) {
	// пустой слайс, должно вернуть 0
    data := []int{}
    assert.Equal(t, 0, maxChunks(data), "пустой слайс должен вернуть 0")

    // len(data) < CHUNKS, функция должна работать напрямую через maximum
    data = []int{5, 10}
    assert.Equal(t, 10, maxChunks(data), "максимум среди {5,10} должен быть 10")

    // len(data) == CHUNKS, каждый чанк по одному элементу
    data = []int{1, 2, 3, 4}
    assert.Equal(t, 4, maxChunks(data), "максимум среди {1,2,3,4} должен быть 4")

    // len(data) > CHUNKS и делится на целое число
    data = []int{1, 5, 3, 9, 2, 8, 7, 6}
    assert.Equal(t, 9, maxChunks(data), "максимум должен быть 9")

    // len(data) > CHUNKS и не делится на целое число, последний чанк длиннее
    data = []int{10, 20, 30, 40, 50, 60, 70}
    assert.Equal(t, 70, maxChunks(data), "максимум должен быть 70")

    // отрицательные числа
    data = []int{-5, -10, -3, -20}
    assert.Equal(t, -3, maxChunks(data), "максимум среди отрицательных должен быть -3")

    // все элементы равны
    data = []int{7, 7, 7, 7}
    assert.Equal(t, 7, maxChunks(data), "максимум должен быть 7")	
}