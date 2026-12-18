package semver

import (
	"errors"
	"fmt"
)

type TagType uint8

const (
	Alpha   TagType = iota // 00
	Beta                   // 01
	RC                     // 10
	Release                // 11
)

type semVer struct {
	Major uint
	Minor uint
	Patch uint
	Tag   TagType
	Build uint
}

const (
	TagMax   = 3
	BuildMin = 1
	BuildMax = 3
)

var ErrorBounds = errors.New("semver: field out of range")

func (s TagType) String() string {
	switch s {
	// these are listed in order of precedence:
	case Alpha:
		return "alpha"
	case Beta:
		return "beta"
	case RC:
		return "rc"
	case Release:
		return "release"
	default:
		panic(fmt.Sprintf("semver: invalid TagType %d", uint8(s)))
	}
}

// compare two values, ignoring the tag/build suffix
// this allows direct comparison of versions on major.minor.patch
// returns 1 if w>v, -1 if w<v and 0 if w==v
func Compare[T uint16 | uint32](v, w T) int {
	var mask T
	switch any(v).(type) {
	case uint16: // 4 bits
		mask = 15
	case uint32: // 8 bits
		mask = 255
	}

	if v&^mask == w&^mask {
		return 0
	}
	if w > v {
		return 1
	}
	return -1
}
