package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
    tests := []struct {
        name    string
        size    int
        wantLen int
        wantNil bool
    }{
        {"positive size", 10, 10, false},
        {"zero size", 0, 0, true},       // ожидаем nil
        {"negative size", -5, 0, true},  // ожидаем nil
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            data := generateRandomElements(tt.size)

            if tt.wantNil {
                assert.Nil(t, data, "для size=%d должен вернуться nil", tt.size)
            } else {
                assert.Equal(t, tt.wantLen, len(data), "слайс должен быть длиной %d", tt.wantLen)
                // проверка сгенерированных чисел
                for _, v := range data {
                    // для rnd.Int() проверяем только, что это int и >= 0
                    assert.GreaterOrEqual(t, v, 0)
                }
            }
        })
    }
}

func TestMaximum(t *testing.T) {
    tests := []struct {
        name string
        data []int
        want int
    }{
        {"empty slice", []int{}, 0},
        {"single element", []int{123}, 123},
        {"positive numbers", []int{1, 5, 3, 9, 2}, 9},
        {"negative numbers", []int{-5, -10, -3}, -3},
        {"all equal", []int{7, 7, 7}, 7},
        {"large values", []int{100, 999_999, 500_000, 123}, 999_999},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := maximum(tt.data)
            assert.Equal(t, tt.want, got, "case %s failed", tt.name)
        })
    }
}

func TestMaxChunks(t *testing.T) {
    tests := []struct {
        name string
        data []int
        want int
    }{
        {"empty slice", []int{}, 0},
        {"len < CHUNKS", []int{5, 10}, 10},
        {"len == CHUNKS", []int{1, 2, 3, 4}, 4},
        {"len > CHUNKS exact division", []int{1, 5, 3, 9, 2, 8, 7, 6}, 9},
        {"len > CHUNKS non-exact division", []int{10, 20, 30, 40, 50, 60, 70}, 70},
        {"negative values", []int{-5, -10, -3, -20}, -3},
        {"all equal", []int{7, 7, 7, 7}, 7},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := maxChunks(tt.data)
            assert.Equal(t, tt.want, got)
        })
    }
}