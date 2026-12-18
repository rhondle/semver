# SemVer

_Encode/decode packed semver-compliant version values to/from uin16 or uint32_


__Encode/Decode__
```go
  version, _ := ver.EncodeSemVer16(ver.SemVer16{  Major: 1,
                                                  Minor: 0,
                                                  Patch: 1,
                                                  Tag: ver.Alpha,
                                                  Build: 3})

  fmt.Println(version, "->", ver.DecodeSemVer16(ver).String())
```
_Prints `4114 -> 1.0.1 alpha-3`_

__Compare__

Usually, comparing major.minor.patch (ignoring tag/build) is preferred. For this, use the helper `Compare`:

```go
  ver.Compare(4113, 4118)
  // == 0

  ver.Compare(4113, 4128)
  // == 1

```

However, if you explicitly want to make an exact comparison - including the tag and build - compare the values directly:

```go
  var fileVersion uint16
  if err := binary.Read(f, binary.LittleEndian, &fileVersion); err != nil {
    panic(err)
  }

  thisVersion, err := ver.EncodeSemVer16(ver.SemVer16{ Major: 1,
                                                    Minor: 0,
                                                    Patch: 1,
                                                    Tag: ver.Beta,
                                                    Build: 1})
  if err != nil {
    panic(err)
  }

  // just compare versions directly
  if fileVersion < thisVersion {
    // do something
  }
```

## uint16

Packs and unpacks version values to and from a uint16. If your project doesn't require the conservation of a few bytes, use the 32-bit version instead.

_Encoding_

The Major, Minor and Patch are each encoded as 4 bits each; with a range of 2^4 or 0-15 for each field.

The remaining four bits are split into `Tag` and `Build`, allowing versioned tags for `alpha-`, `beta-`, `rc-`. Note that `.String()` ignores the `build` value for `release`.
nb. Due to the constraints of uint16, only build versions 1..4 are supported (eg, `rc-3`).

```
     1
     2   8   4 2 0
  MMMMmmmmppppssvv
     |   |   | | |
     |   |   | | +-- build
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
  Build      uint
```

## uint32

If storage constraints are not a concern, then use this version instead. The layout follows the 16-bit version, but expands the major/minor/patch fields to 8 bits (0-255) and the build version to 6 bits (1-65).

```
         2       1 
         4       6       8 6     0
  MMMMMMMMmmmmmmmmppppppppssvvvvvv
         |       |       | |     |
         |       |       | |     +-- build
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
