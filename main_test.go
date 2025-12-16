package main

// Пишите тесты в этом файле
import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{"zero size", 0, 0},
		{"positive size", 100, 100},
		{"negative size", -5, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := generateRandomElements(tt.size)
			
			assert.Equal(t, tt.expected, len(data))
			
			if tt.size > 0 {
				for i, v := range data {
					assert.GreaterOrEqual(t, v, 0, "data[%d] must be >= 0", i)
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
		{
			name: "пустой слайс",
			data: []int{},
			want: 0,
		},
		{
			name: "один элемент",
			data: []int{42},
			want: 42,
		},
		{
			name: "несколько положительных",
			data: []int{1, 5, 3, 10, 2},
			want: 10,
		},
		{
			name: "отрицательные числа",
			data: []int{-5, -1, -10},
			want: -1,
		},
		{
			name: "повторяющиеся значения",
			data: []int{7, 7, 7},
			want: 7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "пустой слайс",
			data: []int{},
			want: 0,
		},
		{
			name: "один элемент",
			data: []int{42},
			want: 42,
		},
		{
			name: "меньше элементов чем CHUNKS",
			data: []int{1, 2, 3, 4, 5}, 
			want: 5,
		},
		{
			name: "несколько элементов",
			data: []int{1, 5, 3, 10, 2, 8, 6, 4, 9, 7},
			want: 10,
		},
		{
			name: "отрицательные числа",
			data: []int{-5, -1, -10, -3, -7},
			want: -1,
		},
		{
			name: "одинаковые значения",
			data: []int{7, 7, 7, 7, 7, 7, 7, 7, 7, 7},
			want: 7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			assert.Equal(t, tt.want, got, "maxChunks(%v) = %d, want %d", tt.data, got, tt.want)
		})
	}
}