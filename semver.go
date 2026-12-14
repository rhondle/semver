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
	Major      uint
	Minor      uint
	Patch      uint
	Tag        TagType
	TagVersion uint
}

const (
	TagMax        = 3
	TagVersionMin = 1
	TagVersionMax = 4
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
