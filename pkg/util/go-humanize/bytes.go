package humanize

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// IEC Sizes.
// kibis of bits
const (
	Byte = 1 << (iota * 10)
	KiByte
	MiByte
	GiByte
	TiByte
	PiByte
	EiByte
)

// SI Sizes.
const (
	IByte = 1
	KByte = IByte * 1000
	MByte = KByte * 1000
	GByte = MByte * 1000
	TByte = GByte * 1000
	PByte = TByte * 1000
	EByte = PByte * 1000
)

// IEC size.
type IEC uint64

// Positioins kibis of bits
const (
	By IEC = iota
	KiB
	MiB
	GiB
	TiB
	PiB
	EiB
)

// SI size
type DSI uint64

const (
	B DSI = iota
	KB
	MB
	GB
	TB
	PB
	EB
)

var bytesSizeTable = map[string]uint64{
	"b":   Byte,
	"kib": KiByte,
	"kb":  KByte,
	"mib": MiByte,
	"mb":  MByte,
	"gib": GiByte,
	"gb":  GByte,
	"tib": TiByte,
	"tb":  TByte,
	"pib": PiByte,
	"pb":  PByte,
	"eib": EiByte,
	"eb":  EByte,
	// Without suffix
	"":   Byte,
	"ki": KiByte,
	"k":  KByte,
	"mi": MiByte,
	"m":  MByte,
	"gi": GiByte,
	"g":  GByte,
	"ti": TiByte,
	"t":  TByte,
	"pi": PiByte,
	"p":  PByte,
	"ei": EiByte,
	"e":  EByte,
}

func logn(n, b float64) float64 {
	return math.Log(n) / math.Log(b)
}

func suffix(s uint64, base float64, to uint64) float64 {
	if s == 0 {
		return float64(to)
	}
	// for byte logn will decide to size
	var e float64
	if to == uint64(By) {
		e = math.Floor(logn(float64(s), base))
	} else {
		e = float64(to)
	}
	return e
}

func humanateBytes(s uint64, base float64, to uint64) float64 {
	if s == 0 {
		return float64(s)
	}
	val := math.Floor(float64(s)/math.Pow(base, float64(to))*10+0.5) / 10
	return val
}

func sizeString(val float64, sizes []string, to uint64) string {
	suffix := sizes[int(to)]
	f := "%.2f %s"
	if val < 10 {
		f = "%.1f %s"
	}
	return fmt.Sprintf(f, val, suffix)
}

func Bytes(s uint64) string {
	return DecimalSI(s, B)
}

// Bytes produces a human readable representation of an SI size.
//
// See also: ParseBytes.
//
// Bytes(82854982, MB) -> 83 MB
// Bytes(82854982, uint64(0)) // unknow size conversion use
func DecimalSI(s uint64, to DSI) string {
	sizes := []string{"B", "KB", "MB", "GB", "TB", "PB", "EB"}
	sto := suffix(s, 1000, uint64(to))
	return sizeString(humanateBytes(s, 1000, uint64(sto)), sizes, uint64(sto))
}

// IBytes produces a human readable representation of an IEC size.
//
// See also: ParseBytes.
//
// IBytes(82854982, MiB) -> 79 MiB
// IBytes(82854982, uint64(2)) -> 79 MiB
func BinarySI(s uint64, to IEC) string {
	sizes := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	sto := suffix(s, 1024, uint64(to))
	return sizeString(humanateBytes(s, 1024, uint64(sto)), sizes, uint64(sto))
}

func DecimalSINumber(s uint64, to DSI) uint64 {
	return uint64(humanateBytes(s, 1024, uint64(to)))
}

// IBytes(82854982, MiB) -> 79
// IBytes(82854982, uint64(2)) -> 79
func BinarySINumber(s uint64, to IEC) uint64 {
	return uint64(humanateBytes(s, 1024, uint64(to)))
}

func BinarySIVal(s uint64, to IEC) float64 {
	return humanateBytes(s, 1024, uint64(to))
}

// ParseBytes parses a string representation of bytes into the number
// of bytes it represents.
//
// See Also: Bytes, IBytes.
//
// ParseBytes("42 MB") -> 42000000, nil
// ParseBytes("42 mib") -> 44040192, nil
func ParseBytes(s string) (uint64, error) {
	lastDigit := 0
	hasComma := false
	for _, r := range s {
		if !(unicode.IsDigit(r) || r == '.' || r == ',') {
			break
		}
		if r == ',' {
			hasComma = true
		}
		lastDigit++
	}

	num := s[:lastDigit]
	if hasComma {
		num = strings.Replace(num, ",", "", -1)
	}

	f, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0, err
	}

	extra := strings.ToLower(strings.TrimSpace(s[lastDigit:]))
	if m, ok := bytesSizeTable[extra]; ok {
		f *= float64(m)
		if f >= math.MaxUint64 {
			return 0, fmt.Errorf("too large: %v", s)
		}
		return uint64(f), nil
	}

	return 0, fmt.Errorf("unhandled size name: %v", extra)
}
