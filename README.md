# SemVer

_SemVer flavored versioning for binary files: Encode/decode packed semver-compliant version values to/from uint16 or uint32_

__Encode/Decode__
```go
    version, _ := v.EncodeSemVer16(v.SemVer16{  Major: 1,
                                                Minor: 0,
                                                Patch: 1,
                                                Tag:   v.Alpha,
                                                Build: 3})
    
    fmt.Println(version, "->", v.DecodeSemVer16(ver).String())
```
_Prints `4114 -> 1.0.1-alpha.3`_

__Compare__

There are two ways to easily compare versions: including or excluding the tag and build values.

To only compare _major.minor.patch_ (ignoring tag/build) - use the `Compare` helper function; otherwise, just compare the values directly.

```go
    // read a packed value from a file, and compare it

    var fileVersion uint16
    if err := binary.Read(f, binary.LittleEndian, &fileVersion); err != nil {
        panic(err)
    }
    
    thisVersion, err := v.EncodeSemVer16(v.SemVer16{  Major: 1,
                                                      Minor: 0,
                                                      Patch: 1,
                                                      Tag:   v.Beta,
                                                      Build: 1})
    if err != nil {
        panic(err)
    }

    fmt.Println("thisVersion: ", v.DecodeSemVer16(thisVersion).String())
    fmt.Println("fileVersion: ", v.DecodeSemVer16(fileVersion).String())

    fmt.Print("Using Compare()  : ")
    switch v.Compare(fileVersion, thisVersion) {
        case 0:
        fmt.Println("Equal")
        
        case 1:
        fmt.Println("Newer")
        
        case -1:
        fmt.Println("Older")
    }

    fmt.Print("Direct comparison: ")
    switch {
        case fileVersion == thisVersion:
        fmt.Println("Equal")
        
        case fileVersion > thisVersion:
        fmt.Println("Newer")
        
        case fileVersion < thisVersion:
        fmt.Println("Older")
    }
    
```

_output_
```
thisVersion:  1.0.1-beta.1
fileVersion:  1.0.1-beta.2
Using Compare()  : Equal
Direct comparison: Newer

```

## uint16

Packs and unpacks version values to or from a uint16.

The Major, Minor and Patch are each encoded as 4 bits each; with a range of `2^4 (0-15)` for each field.

The remaining four bits are split into `Tag` and `Build`, allowing versioned tags for `alpha-`, `beta-`, `rc-`. Note that `.String()` ignores the tag and build for `release`; if this is not desirable for your application, you may need to implement your own String() variant.

Note: Due to the constraints of uint16, only build versions 1..4 are supported (eg, `rc-3`).

If these limitations aren't sufficient for your application, consider using 32-bit instead.

_Examples_
```
1.0.9-alpha-2
15.15.15-rc.4
```

_Bitmask_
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

These functions and methods are available:
```
  func EncodeSemVer16(v SemVer16) (uint16, error)
  func DecodeSemVer16(v uint16) SemVer16
  func (v SemVer16) String() string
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

The layout follows the 16-bit version, but expands the major/minor/patch fields to 8 bits (0-255) and the build version to 6 bits (1-65).

_Examples_
```
1.5.29-alpha.9
255.255.255-rc.64
```

_Bitmask_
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

These functions and methods are available:
```
  func EncodeSemVer32(v SemVer32) (uint32, error)
  func DecodeSemVer32(v uint32) SemVer32
  func (v SemVer32) String() string
```
