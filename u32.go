package semver

import "fmt"

type SemVer32 semVer

const (
	Major32Max     = 255
	Minor32Max     = 255
	Patch32Max     = 255
	buildVersionMask = 1<<6 - 1 // 0x3F
)

func EncodeSemVer32(v SemVer32) (uint32, error) {
	if v.Major > Major32Max || v.Minor > Minor32Max || v.Patch > Patch32Max ||
		v.Tag > Release || v.Build < BuildMin || v.Build > BuildMax {
		return 0, fmt.Errorf("%w: major=%d (max %d), minor=%d (max %d), patch=%d (max %d), tag=%d (max %d), tagversion=%d (range %d-%d)", ErrorBounds,
			v.Major, Major32Max, v.Minor, Minor32Max, v.Patch, Patch32Max, v.Tag, Release, v.Build, BuildMin, BuildMax)
	}
	stored := v.Build - BuildMin
	return uint32(v.Major)<<24 |
		uint32(v.Minor)<<16 |
		uint32(v.Patch)<<8 |
		uint32(v.Tag)<<6 |
		uint32(stored)&buildVersionMask, nil
}

func DecodeSemVer32(v uint32) SemVer32 {
	return SemVer32{
		Major:      uint(v>>24) & Major32Max,
		Minor:      uint(v>>16) & Minor32Max,
		Patch:      uint(v>>8) & Patch32Max,
		Tag:        TagType((v >> 6) & BuildMax),
		Build:      uint(v&buildVersionMask) + BuildMin,
	}
}

func (s SemVer32) String() string {
	if s.Tag == Release {
		return fmt.Sprintf("%d.%d.%d %s", s.Major, s.Minor, s.Patch, s.Tag)
	} else {
		return fmt.Sprintf("%d.%d.%d %s-%d", s.Major, s.Minor, s.Patch, s.Tag, s.Build)
	}
}
