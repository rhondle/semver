# SemVer

_Encode/decode packed semver-compliant version values to/from uin16 or uint32_


__Encode__
```go
  version, _ := ver.EncodeSemVer16(ver.SemVer16{  Major: 1,
                                                  Minor: 0,
                                                  Patch: 1,
                                                  Tag: ver.Alpha,
                                                  TagVersion: 3})
```

__Decode__
```go
version := 4117
fmt.Println(ver.DecodeSemVer16(ver).String())
```

_Prints `1.0.1 beta-1`_

__Compare__
```go
  // 4114
  oldVersion, _ := ver.EncodeSemVer16(ver.SemVer16{ Major: 1,
                                                    Minor: 0,
                                                    Patch: 1,
                                                    Tag: ver.Alpha,
                                                    TagVersion: 3})

  // 4116
  newVersion, _ := ver.EncodeSemVer16(ver.SemVer16{ Major: 1,
                                                    Minor: 0,
                                                    Patch: 1,
                                                    Tag: ver.Beta,
                                                    TagVersion: 1})

  // just compare versions directly
  if newVersion > oldVersion {
    // newer
  }
```

## uint16

Packs and unpacks version values to and from a uint16. If your project doesn't require the conservation of a few bytes, use the 32-bit version instead.

_Encoding_

The Major, Minor and Patch are each encoded as 4 bits each; with a range of 2^4 or 0-15 for each field.

The remaining four bits are split into Tag and Tag Version, allowing versioned tags for alpha-, beta-, rc- and release. Due to the constraints of uint16, only tagged versions 1..4 are supported (eg, rc-3).

If this poses an issue for your application, use the 32-bit version instead.

```
  1111110000000000
  5432109876543210
  MMMMmmmmppppssvv
     |   |   | | |
     |   |   | | +-- build version
     |   |   | +---- tag
     |   |   +------ patch
     |   +---------- minor
     +-------------- major
```


These functions and methods are available for 16-bit version tags:
```
  func EncodeSemVer16(v SemVer16) (uint16, error)
  func DecodeSemVer16(v uint16) SemVer16
  func (s SemVer16) String() string
```

Both the 16 and 32 bit versions rely on the same type, called `SemVer16` and `SemVer32` respectively:
```go
  Major      uint
  Minor      uint
  Patch      uint
  Tag        TagType
  TagVersion uint
```

## uint32

If storage constraints are not a concern, then use this version instead. The layout follows the 16-bit version, but expands the major/minor/patch fields to 8 bits and the build version to 6 bits.

```
  33222222222211111111110000000000
  10987654321098765432109876543210
  MMMMMMMMmmmmmmmmppppppppssvvvvvv
         |       |       | |     |
         |       |       | |     +-- build version
         |       |       | +-------- tag
         |       |       +---------- patch
         |       +------------------ minor
         +-------------------------- major
```

These functions and methods are available for 32-bit version tags:


```
  func EncodeSemVer32(v SemVer32) (uint32, error)
  func DecodeSemVer32(v uint32) SemVer16
  func (s SemVer32) String() string
```
