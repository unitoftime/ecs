package ecs

import (
	"fmt"
	"math/bits"
	"strings"
)

// Note: you can increase max component size by increasing numMaskBlocks
const numMaskBlocks = 5
const maxComponentId = (numMaskBlocks * 64) - 1 // 5 maskBlocks = 319 components (id 0 is reserved as invalid)

var blankArchMask archetypeMask

// One bit per component id, so it supports maximum maxComponentId unique component types (id 0 is reserved as invalid)
type archetypeMask [numMaskBlocks]uint64 // TODO: can/should I make this configurable?
func (a archetypeMask) String() string {
	var sb strings.Builder
	sb.WriteString("0x")
	for _, block := range a {
		fmt.Fprintf(&sb, "%x", block)
	}
	return sb.String()
}

func buildArchMask(comps ...Component) archetypeMask {
	var mask archetypeMask
	for _, comp := range comps {
		// Ranges: [0, 64), [64, 128), [128, 192), [192, 256)
		c := comp.CompId()
		idx := c / 64
		offset := c - (64 * idx)
		mask[idx] |= (1 << offset)
	}
	return mask
}
func buildArchMaskFromAny(comps ...any) archetypeMask {
	var mask archetypeMask
	for _, comp := range comps {
		// Ranges: [0, 64), [64, 128), [128, 192), [192, 256)
		c := name(comp)
		idx := c / 64
		offset := c - (64 * idx)
		mask[idx] |= (1 << offset)
	}
	return mask
}
func buildArchMaskFromId(compIds ...CompId) archetypeMask {
	var mask archetypeMask
	for _, c := range compIds {
		// Ranges: [0, 64), [64, 128), [128, 192), [192, 256)
		idx := c / 64
		offset := c - (64 * idx)
		mask[idx] |= (1 << offset)
	}
	return mask
}

func (m *archetypeMask) addComponent(compId CompId) {
	// Ranges: [0, 64), [64, 128), [128, 192), [192, 256)
	idx := compId / 64
	offset := compId - (64 * idx)
	m[idx] |= (1 << offset)
}

func (m *archetypeMask) removeComponent(compId CompId) {
	// Ranges: [0, 64), [64, 128), [128, 192), [192, 256)
	idx := compId / 64
	offset := compId - (64 * idx)
	m[idx] &= ^(1 << offset)
}

// Performs a bitwise OR on the base mask `m` with the added mask `a`
func (m archetypeMask) bitwiseOr(a archetypeMask) archetypeMask {
	for i := range m {
		m[i] = m[i] | a[i]
	}
	return m
}

// Performs a bitwise AND on the base mask `m` with the added mask `a`
func (m archetypeMask) bitwiseAnd(a archetypeMask) archetypeMask {
	for i := range m {
		m[i] = m[i] & a[i]
	}
	return m
}

// Clears every bit in m based on the bits set in 'c'
func (m archetypeMask) bitwiseClear(c archetypeMask) archetypeMask {
	for i := range m {
		m[i] = m[i] & (^c[i])
	}
	return m
}

// m: 0x1010
// c: 0x1100
//!c: 0x0011
// f: 0x0010

// Checks to ensure archetype m contains archetype a
// Returns true if every bit in m is also set in a
// Returns false if at least one set bit in m is not set in a
func (m archetypeMask) contains(a archetypeMask) bool {
	// Logic: Bitwise AND on every segment, if the 'check' result doesn't match m[i] for that segment
	// then we know there was a bit in a[i] that was not set
	var check uint64
	for i := range m {
		check = m[i] & a[i]
		if check != m[i] {
			return false
		}
	}
	return true
}

// Checks to see if a mask m contains the supplied componentId
// Returns true if the bit location in that mask is set, else returns false
func (m archetypeMask) hasComponent(compId CompId) bool {
	// Ranges: [0, 64), [64, 128), [128, 192), [192, 256)
	idx := compId / 64
	offset := compId - (64 * idx)
	return (m[idx] & (1 << offset)) != 0
}

// Generates and returns a list of every componentId that this archetype contains
func (m archetypeMask) getComponentList() []CompId {
	return m.appendComponentIds(make([]CompId, 0))
}

// Appends every componentId set in the mask to slice, in ascending order
// Note: This only visits the set bits, so it costs the number of components in the mask, not maxComponentId
func (m archetypeMask) appendComponentIds(slice []CompId) []CompId {
	for i, block := range m {
		for block != 0 {
			offset := bits.TrailingZeros64(block)
			slice = append(slice, CompId(i*64+offset))
			block &= block - 1 // Clear the lowest set bit
		}
	}
	return slice
}
