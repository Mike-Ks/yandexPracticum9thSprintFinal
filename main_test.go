package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//задание по тестам весьма расплывчатое, не понятно, какие входные данные могут меняться,
//константы же нельзя менять.Наверное.
//также в ТЗ не сказано делать ли тест для MaxChunks, это странно, что-нибудь всё-таки напишу

// TestGenerateRandomElements checks generation of random numbers slice
func TestGenerateRandomElements(t *testing.T) {
	t.Run("normal size", func(t *testing.T) {
		size := 50
		data := generateRandomElements(size)
		require.Len(t, data, size, "ожидаем срез длины %d", size)

		for i, v := range data {
			if v < 0 {
				t.Fatalf("элемент %d < 0: %d", i, v)
			}
		}
	})

	t.Run("zero size", func(t *testing.T) {
		data := generateRandomElements(0)
		require.Equal(t, 0, len(data), "ожидаем пустой слайс для size==0")
	})

	t.Run("negative size", func(t *testing.T) {
		data := generateRandomElements(-5)
		require.True(t, data == nil, "ожидаем nil для отрицательного размера")
	})
}

// TestMaximum checks synchronous search of max number in slice
func TestMaximum(t *testing.T) {
	t.Run("empty slice", func(t *testing.T) {
		got := maximum([]int{})
		assert.Equal(t, 0, got, "для пустого слайса должен вернуться 0")
	})

	t.Run("single element", func(t *testing.T) {
		got := maximum([]int{42})
		assert.Equal(t, 42, got, "для слайса из одного элемента ожидаем этот элемент")
	})

	t.Run("all negative", func(t *testing.T) {
		data := []int{-10, -3, -20, -5}
		got := maximum(data)
		assert.Equal(t, -3, got, "в слайсе все значения отрицательные, ожидаем наибольшее")
	})

	t.Run("mixed values", func(t *testing.T) {
		data := []int{0, 5, -2, 99, 7, 99}
		got := maximum(data)
		assert.Equal(t, 99, got, "слайс с  положительными, отрицательными значениями и нулём")
	})
}

// TestMaxChunks checks asynchronous search of max number in slice
func TestMaxChunks(t *testing.T) {
	t.Run("empty slice", func(t *testing.T) {
		got := maxChunks([]int{})
		assert.Equal(t, 0, got, "для пустого слайса должен вернуться 0")
	})

	t.Run("single element", func(t *testing.T) {
		got := maxChunks([]int{42})
		assert.Equal(t, 42, got, "для слайса из одного элемента ожидаем этот элемент")
	})

	t.Run("all negative", func(t *testing.T) {
		data := []int{-10, -3, -20, -5, -56, -23525, -76, -9999999, -545}
		got := maxChunks(data)
		assert.Equal(t, -3, got, "в слайсе все значения отрицательные, ожидаем наибольшее")
	})

	t.Run("mixed values", func(t *testing.T) {
		data := []int{0, 5, 76, 45, 55, -2, 99, 7, 99}
		got := maxChunks(data)
		assert.Equal(t, 99, got, "слайс с  положительными, отрицательными, повторяющимися значениями и нулём")
	})

	t.Run("compare results of two approaches", func(t *testing.T) {
		data := generateRandomElements(9000)

		seq := maximum(data)
		par := maxChunks(data)
		assert.Equal(t, seq, par, "результат поиска двумя функциями не может отличаться")
	})

	t.Run("len less than CHUNKS", func(t *testing.T) {
		data := []int{2, 9, 5, 1, 35, 77}
		got := maxChunks(data)
		assert.Equal(t, 77, got, "неожиданное значение для слайса, короче, чем CHUNKS")
	})
}
