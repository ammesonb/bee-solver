package main

import "math/bits"

const a rune = 'a'

// ToBit converts a given letter to the uint32 bitmask version
func ToBit(letter rune) uint32 {
	return 1 << (letter - a)
}

func ToMask(chars string) uint32 {
	mask := uint32(0)
	for _, char := range chars {
		mask |= ToBit(char)
	}

	return mask
}

// FromIndex converts an index back to the character it represents
func FromIndex(idx int) rune {
	return a + rune(idx)
}

// ToBytes converts a 32-bit mask to four 8-byte chunks
func ToBytes(mask uint32) []byte {
	bytes := make([]byte, 4)
	for i, _ := range bytes {
		// Capture lowest 8 bytes on each pass
		bytes[i] = byte(mask & 255)
		mask = mask >> 8
	}
	return bytes
}

// FromBytes converts the bytes back to the 32-bit mask
func FromBytes(data []byte) uint32 {
	number := uint32(0)

	for idx, val := range data {
		// Cast before bitshifting, to avoid overflow
		number |= uint32(val) << (8 * idx)
	}
	return number
}

// For each bit in the mask, run a callback with its position, value, and if it's set.
// Callback can return true to stop iteration.
func IterMask(mask uint32, fn func(pos int, val uint32, set bool) bool) {
	idx := 0
	// For each bit in the mask
	for idx < 32 {
		val := uint32(1 << idx)
		set := mask&val > 0
		if stop := fn(idx, val, set); stop {
			break
		}
		idx++
	}
}

// BitsBefore counts the number of bits set before the given bit
func BitsBefore(mask uint32, bit uint32) int {
	return bits.OnesCount32(mask & (bit - 1))
}
