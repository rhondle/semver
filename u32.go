package semver

import "fmt"

type SemVer32 semVer

const (
	Major32Max     = 255
	Minor32Max     = 255
	Patch32Max     = 255
	tagVersionMask = 1<<6 - 1 // 0x3F
)

func EncodeSemVer32(v SemVer32) (uint32, error) {
	if v.Major > Major32Max || v.Minor > Minor32Max || v.Patch > Patch32Max ||
		v.Tag > Release || v.TagVersion < TagVersionMin || v.TagVersion > TagVersionMax {
		return 0, fmt.Errorf("%w: major=%d (max %d), minor=%d (max %d), patch=%d (max %d), tag=%d (max %d), tagversion=%d (range %d-%d)", ErrorBounds,
			v.Major, Major32Max, v.Minor, Minor32Max, v.Patch, Patch32Max, v.Tag, Release, v.TagVersion, TagVersionMin, TagVersionMax)
	}
	stored := v.TagVersion - TagVersionMin
	return uint32(v.Major)<<24 |
		uint32(v.Minor)<<16 |
		uint32(v.Patch)<<8 |
		uint32(v.Tag)<<6 |
		uint32(stored)&tagVersionMask, nil
}

func DecodeSemVer32(v uint32) SemVer32 {
	return SemVer32{
		Major:      uint(v>>24) & Major32Max,
		Minor:      uint(v>>16) & Minor32Max,
		Patch:      uint(v>>8) & Patch32Max,
		Tag:        TagType((v >> 6) & TagMax),
		TagVersion: uint(v&tagVersionMask) + TagVersionMin,
	}
}

func (s SemVer32) String() string {
	if s.Tag == Release {
		return fmt.Sprintf("%d.%d.%d %s", s.Major, s.Minor, s.Patch, s.Tag)
	} else {
		return fmt.Sprintf("%d.%d.%d %s-%d", s.Major, s.Minor, s.Patch, s.Tag, s.TagVersion)
	}
}
