package semver

import (
	"errors"
	"testing"
)

func TestEncodeDecodeUint16(t *testing.T) {
	cases := []struct {
		name string
		in   SemVer16
		want uint16
	}{
		{"min", SemVer16{0, 0, 0, Alpha, 1}, 0x0000},
		{"max", SemVer16{15, 15, 15, Release, 4}, 0xFFFF},
		{"major max", SemVer16{15, 0, 0, Alpha, 1}, 0xF000},
		{"minor max", SemVer16{0, 15, 0, Alpha, 1}, 0x0F00},
		{"patch max", SemVer16{0, 0, 15, Alpha, 1}, 0x00F0},
		{"alpha build min", SemVer16{1, 0, 0, Alpha, 1}, 0x1000},
		{"beta build min", SemVer16{1, 0, 0, Beta, 1}, 0x1004},
		{"rc build min", SemVer16{1, 0, 0, RC, 1}, 0x1008},
		{"release build min", SemVer16{1, 0, 0, Release, 1}, 0x100C},
		{"build max", SemVer16{1, 0, 0, Alpha, 4}, 0x1003},
		{"1.2.3 beta.1", SemVer16{1, 2, 3, Beta, 1}, 0x1234},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := EncodeSemVer16(c.in)
			if err != nil {
				t.Fatalf("EncodeSemVer16(%+v) error: %v", c.in, err)
			}
			if got != c.want {
				t.Errorf("EncodeSemVer16(%+v) = %#04x, want %#04x", c.in, got, c.want)
			}
			if back := DecodeSemVer16(c.want); back != c.in {
				t.Errorf("DecodeSemVer16(%#04x) = %+v, want %+v", c.want, back, c.in)
			}
		})
	}

	t.Run("round trip all 65536 values", func(t *testing.T) {
		for x := 0; x <= 0xFFFF; x++ {
			v := DecodeSemVer16(uint16(x))
			got, err := EncodeSemVer16(v)
			if err != nil {
				t.Fatalf("EncodeSemVer16(DecodeSemVer16(%#04x)) error: %v", x, err)
			}
			if got != uint16(x) {
				t.Fatalf("round trip %#04x -> %+v -> %#04x", x, v, got)
			}
		}
	})
}

func TestEncodeDecodeUint32(t *testing.T) {
	cases := []struct {
		name string
		in   SemVer32
		want uint32
	}{
		{"min", SemVer32{0, 0, 0, Alpha, 1}, 0x00000000},
		{"max", SemVer32{255, 255, 255, Release, 64}, 0xFFFFFFFF},
		{"major max", SemVer32{255, 0, 0, Alpha, 1}, 0xFF000000},
		{"minor max", SemVer32{0, 255, 0, Alpha, 1}, 0x00FF0000},
		{"patch max", SemVer32{0, 0, 255, Alpha, 1}, 0x0000FF00},
		{"rc tag", SemVer32{0, 0, 0, RC, 1}, 0x00000080},
		{"release tag", SemVer32{0, 0, 0, Release, 1}, 0x000000C0},
		{"build max", SemVer32{0, 0, 0, Alpha, 64}, 0x0000003F},
		{"1.2.3 beta.1", SemVer32{1, 2, 3, Beta, 1}, 0x01020340},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := EncodeSemVer32(c.in)
			if err != nil {
				t.Fatalf("EncodeSemVer32(%+v) error: %v", c.in, err)
			}
			if got != c.want {
				t.Errorf("EncodeSemVer32(%+v) = %#08x, want %#08x", c.in, got, c.want)
			}
			if back := DecodeSemVer32(c.want); back != c.in {
				t.Errorf("DecodeSemVer32(%#08x) = %+v, want %+v", c.want, back, c.in)
			}
		})
	}

	t.Run("boundary round trip", func(t *testing.T) {
		nums := []uint{0, 1, 127, 128, 254, 255}
		builds := []uint{1, 2, 63, 64}
		tags := []TagType{Alpha, Beta, RC, Release}
		for _, maj := range nums {
			for _, min := range nums {
				for _, pat := range nums {
					for _, b := range builds {
						for _, tag := range tags {
							in := SemVer32{maj, min, pat, tag, b}
							packed, err := EncodeSemVer32(in)
							if err != nil {
								t.Fatalf("EncodeSemVer32(%+v) error: %v", in, err)
							}
							if out := DecodeSemVer32(packed); out != in {
								t.Fatalf("round trip %+v -> %#08x -> %+v", in, packed, out)
							}
						}
					}
				}
			}
		}
	})
}

func TestEncodeOutOfRange(t *testing.T) {
	t.Run("uint16", func(t *testing.T) {
		cases := []SemVer16{
			{16, 0, 0, Alpha, 1},
			{0, 16, 0, Alpha, 1},
			{0, 0, 16, Alpha, 1},
			{0, 0, 0, Alpha, 0},
			{0, 0, 0, Alpha, 5},
		}
		for _, c := range cases {
			if _, err := EncodeSemVer16(c); !errors.Is(err, ErrorBounds) {
				t.Errorf("EncodeSemVer16(%+v) error = %v, want", c, err)
			}
		}
	})

	t.Run("uint32", func(t *testing.T) {
		cases := []SemVer32{
			{256, 0, 0, Alpha, 1},
			{0, 256, 0, Alpha, 1},
			{0, 0, 256, Alpha, 1},
			{0, 0, 0, Alpha, 0},
			{0, 0, 0, Alpha, 65},
		}
		for _, c := range cases {
			if _, err := EncodeSemVer32(c); !errors.Is(err, ErrorBounds) {
				t.Errorf("EncodeSemVer32(%+v) error = %v, want", c, err)
			}
		}
	})
}

func TestCompare(t *testing.T) {
	cases := []struct {
		name string
		v, w semVer
		want int
	}{
		{"equal", semVer{1, 2, 3, Release, 1}, semVer{1, 2, 3, Release, 1}, 0},
		{"tag and build ignored", semVer{1, 2, 3, Beta, 1}, semVer{1, 2, 3, RC, 4}, 0},
		{"patch: w greater", semVer{1, 2, 4, Release, 1}, semVer{1, 2, 3, Release, 1}, 1},
		{"minor: v greater", semVer{1, 2, 9, Release, 1}, semVer{1, 3, 0, Release, 1}, -1},
		{"major: w greater", semVer{2, 0, 0, Release, 1}, semVer{1, 9, 9, Release, 1}, 1},
		{"max values, tag ignored", semVer{15, 15, 15, Alpha, 1}, semVer{15, 15, 15, Release, 4}, 0},
	}

	for _, c := range cases {
		t.Run(c.name+"/uint16", func(t *testing.T) {
			v, err := EncodeSemVer16(SemVer16(c.v))
			if err != nil {
				t.Fatal(err)
			}
			w, err := EncodeSemVer16(SemVer16(c.w))
			if err != nil {
				t.Fatal(err)
			}
			if got := Compare(v, w); got != c.want {
				t.Errorf("Compare(%#04x, %#04x) = %d, want %d", v, w, got, c.want)
			}
		})

		t.Run(c.name+"/uint32", func(t *testing.T) {
			v, err := EncodeSemVer32(SemVer32(c.v))
			if err != nil {
				t.Fatal(err)
			}
			w, err := EncodeSemVer32(SemVer32(c.w))
			if err != nil {
				t.Fatal(err)
			}
			if got := Compare(v, w); got != c.want {
				t.Errorf("Compare(%#08x, %#08x) = %d, want %d", v, w, got, c.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	t.Run("uint16", func(t *testing.T) {
		cases := []struct {
			v    SemVer16
			want string
		}{
			{SemVer16{1, 2, 3, RC, 3}, "1.2.3-rc.3"},
			{SemVer16{1, 2, 3, Beta, 1}, "1.2.3-beta.1"},
			{SemVer16{0, 0, 0, Alpha, 1}, "0.0.0-alpha.1"},
			{SemVer16{1, 2, 3, Release, 1}, "1.2.3"},
			{SemVer16{15, 15, 15, Beta, 4}, "15.15.15-beta.4"},
		}
		for _, c := range cases {
			if got := c.v.String(); got != c.want {
				t.Errorf("%+v.String() = %q, want %q", c.v, got, c.want)
			}
		}
	})

	t.Run("uint32", func(t *testing.T) {
		cases := []struct {
			v    SemVer32
			want string
		}{
			{SemVer32{1, 2, 3, RC, 3}, "1.2.3-rc.3"},
			{SemVer32{1, 2, 3, Beta, 1}, "1.2.3-beta.1"},
			{SemVer32{0, 0, 0, Alpha, 1}, "0.0.0-alpha.1"},
			{SemVer32{1, 2, 3, Release, 1}, "1.2.3"},
			{SemVer32{255, 255, 255, Beta, 64}, "255.255.255-beta.64"},
		}
		for _, c := range cases {
			if got := c.v.String(); got != c.want {
				t.Errorf("%+v.String() = %q, want %q", c.v, got, c.want)
			}
		}
	})
}

func TestTagTypeString(t *testing.T) {
	want := map[TagType]string{
		Alpha:   "alpha",
		Beta:    "beta",
		RC:      "rc",
		Release: "release",
	}
	for tag, s := range want {
		if got := tag.String(); got != s {
			t.Errorf("TagType(%d).String() = %q, want %q", tag, got, s)
		}
	}

	defer func() {
		if recover() == nil {
			t.Error("TagType(4).String() did not panic")
		}
	}()
	_ = TagType(4).String()
}

