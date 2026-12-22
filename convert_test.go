package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToBit(t *testing.T) {
	type input struct {
		r rune
		v uint32
	}
	values := []input{
		{'a', 1},
		{'e', 1 << 4},
		{'z', 1 << 25},
	}

	for _, inp := range values {
		assert.Equal(t, inp.v, ToBit(inp.r), "Runes convert to correct bit")
	}
}

func TestFromIndex(t *testing.T) {
	assert.Equal(t, 'a', FromIndex(0))
	assert.Equal(t, 'e', FromIndex(4))
	assert.Equal(t, 'z', FromIndex(25))
}

func TestByteMask(t *testing.T) {
	// 00000110 00000000 00010000 00010001
	mask := ToBit('a') | ToBit('e') | ToBit('m') | ToBit('z') | TERMINAL
	bytes := ToBytes(mask)
	assert.Equal(t, []byte{17, 16, 0, 6}, bytes, "Mask converts to bytes")
	assert.Equal(t, mask, FromBytes(bytes), "Bytes converts back to identical mask")
}

func TestIterMask(t *testing.T) {
	mask := ToBit('a') | ToBit('e') | ToBit('m') | ToBit('z') | TERMINAL
	positions := []int{}
	value := uint32(0)
	IterMask(mask, func(pos int, val uint32, set bool) bool {
		if set {
			positions = append(positions, pos)
			value |= val
		}
		return false
	})

	assert.Equal(t, mask, value)
	assert.Equal(t, []int{0, 4, 12, 25, 26}, positions)
}

func TestIterMaskStop(t *testing.T) {
	mask := ToBit('a') | ToBit('e') | ToBit('m') | ToBit('z') | TERMINAL
	positions := []int{}
	value := uint32(0)
	IterMask(mask, func(pos int, val uint32, set bool) bool {
		if set {
			positions = append(positions, pos)
			value |= val
		}
		return val == 16
	})

	assert.Equal(t, ToBit('a')|ToBit('e'), value)
	assert.Equal(t, []int{0, 4}, positions)
}

func TestBitsBefore(t *testing.T) {
	assert.Equal(t, 3, BitsBefore(ToMask("abcd"), ToBit('d')))
	assert.Equal(t, 1, BitsBefore(ToMask("abcd"), ToBit('b')))
	assert.Equal(t, 0, BitsBefore(ToMask("abcd"), ToBit('a')))
	assert.Equal(t, 0, BitsBefore(ToMask("a"), ToBit('a')))
	assert.Equal(t, 0, BitsBefore(ToMask(""), ToBit('b')))
	assert.Equal(t, 2, BitsBefore(ToMask("abd"), ToBit('d')))
}
