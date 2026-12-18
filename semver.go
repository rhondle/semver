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
func Compare[T uint16 | uint32](v, w T) int {
	var mask T
	switch any(v).(type) {
	case uint16:
		mask = 15
	case uint32:
		mask = 255
	}

	v, w = v&^mask, w&^mask

	switch {
	case v < w:
		return -1
	case v > w:
		return 1
	default:
		return 0
	}
}
