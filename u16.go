package semver

import "fmt"

type SemVer16 semVer

const (
	Major16Max = 15
	Minor16Max = 15
	Patch16Max = 15
)

func EncodeSemVer16(v SemVer16) (uint16, error) {
	if v.Major > Major16Max || v.Minor > Minor16Max || v.Patch > Patch16Max ||
		v.Tag > Release || v.TagVersion < TagVersionMin || v.TagVersion > TagVersionMax {
		return 0, fmt.Errorf("%w: major=%d (max %d), minor=%d (max %d), patch=%d (max %d), tag=%d (max %d), tagversion=%d (range %d-%d)", ErrorBounds,
			v.Major, Major16Max, v.Minor, Minor16Max, v.Patch, Patch16Max, v.Tag, Release, v.TagVersion, TagVersionMin, TagVersionMax)
	}
	stored := v.TagVersion - TagVersionMin
	return uint16(v.Major<<12 |
		v.Minor<<8 |
		v.Patch<<4 |
		uint(v.Tag)<<2 |
		stored), nil
}

func DecodeSemVer16(v uint16) SemVer16 {
	return SemVer16{
		Major:      uint(v>>12) & Major16Max,
		Minor:      uint(v>>8) & Minor16Max,
		Patch:      uint(v>>4) & Patch16Max,
		Tag:        TagType((v >> 2) & TagMax),
		TagVersion: uint(v>>0)&(1<<2-1) + TagVersionMin,
	}
}

func (s SemVer16) String() string {
	if s.Tag == Release {
		// ignore build version on release
		return fmt.Sprintf("%d.%d.%d %s", s.Major, s.Minor, s.Patch, s.Tag)
	} else {
		return fmt.Sprintf("%d.%d.%d %s-%d", s.Major, s.Minor, s.Patch, s.Tag, s.TagVersion)
	}
}
