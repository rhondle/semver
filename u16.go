package semver

import "fmt"

type SemVer16 semVer

const (
	Major16Max = 15
	Minor16Max = 15
	Patch16Max = 15
	Build16Max = 4
)

func EncodeSemVer16(v SemVer16) (uint16, error) {
	if v.Major > Major16Max || v.Minor > Minor16Max || v.Patch > Patch16Max ||
		v.Tag > Release || v.Build < BuildMin || v.Build > Build16Max {
		return 0, fmt.Errorf("%w: major=%d (max %d), minor=%d (max %d), patch=%d (max %d), tag=%d (max %d), tagversion=%d (range %d-%d)", ErrorBounds,
			v.Major, Major16Max, v.Minor, Minor16Max, v.Patch, Patch16Max, v.Tag, Release, v.Build, BuildMin, Build16Max)
	}
	tmp := v.Build - BuildMin
	return uint16(v.Major<<12 |
		v.Minor<<8 |
		v.Patch<<4 |
		uint(v.Tag)<<2 |
		tmp), nil
}

func DecodeSemVer16(v uint16) SemVer16 {
	return SemVer16{
		Major: uint(v>>12) & Major16Max,
		Minor: uint(v>>8) & Minor16Max,
		Patch: uint(v>>4) & Patch16Max,
		Tag:   TagType((v >> 2) & TagMax),
		Build: uint(v>>0)&(1<<2-1) + BuildMin,
	}
}

func (v SemVer16) String() string {
	if v.Tag == Release {
		return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	} else {
		return fmt.Sprintf("%d.%d.%d-%s.%d", v.Major, v.Minor, v.Patch, v.Tag, v.Build)
	}
}
