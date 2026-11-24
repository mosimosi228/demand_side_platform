package domain

import (
	"fmt"
	"math/big"
	"net/netip"
	"sort"
	"strings"
)

// CompressIPLines проверяет строки IP-списка и возвращает самое короткое покрытие CIDR.
// Строка — один адрес, один CIDR или включительный диапазон a-b. IPv4 и IPv6 не смешиваются.
// Пересекающиеся и соседние диапазоны сливаются, затем режутся на префиксы.
func CompressIPLines(lines []string) ([]string, error) {
	var v4, v6 []ipSpan

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		span, err := parseIPLine(line)
		if err != nil {
			return nil, fmt.Errorf("%w: «%s» не адрес и не диапазон", ErrValidation, line)
		}
		if span.v4 {
			v4 = append(v4, span)
		} else {
			v6 = append(v6, span)
		}
	}

	out := append(summarizeSpans(v4, 32), summarizeSpans(v6, 128)...)
	return out, nil
}

type ipSpan struct {
	v4         bool
	start, end *big.Int
}

func parseIPLine(line string) (ipSpan, error) {
	if strings.Contains(line, "-") {
		parts := strings.Split(line, "-")
		if len(parts) != 2 {
			return ipSpan{}, errBadIP
		}
		start, err := parsePlainAddr(parts[0])
		if err != nil {
			return ipSpan{}, err
		}
		end, err := parsePlainAddr(parts[1])
		if err != nil {
			return ipSpan{}, err
		}
		if start.Is4() != end.Is4() || addrInt(start).Cmp(addrInt(end)) > 0 {
			return ipSpan{}, errBadIP
		}
		return ipSpan{v4: start.Is4(), start: addrInt(start), end: addrInt(end)}, nil
	}

	if strings.Contains(line, "/") {
		prefix, err := netip.ParsePrefix(strings.TrimSpace(line))
		if err != nil || !prefix.IsValid() || prefix.Addr().Zone() != "" || prefix.Addr().Is4In6() {
			return ipSpan{}, errBadIP
		}
		prefix = prefix.Masked()
		bits := 32
		if !prefix.Addr().Is4() {
			bits = 128
		}
		start := addrInt(prefix.Addr())
		size := new(big.Int).Lsh(big.NewInt(1), uint(bits-prefix.Bits()))
		end := new(big.Int).Sub(new(big.Int).Add(start, size), big.NewInt(1))
		return ipSpan{v4: prefix.Addr().Is4(), start: start, end: end}, nil
	}

	addr, err := parsePlainAddr(line)
	if err != nil {
		return ipSpan{}, err
	}
	n := addrInt(addr)
	return ipSpan{v4: addr.Is4(), start: n, end: new(big.Int).Set(n)}, nil
}

var errBadIP = fmt.Errorf("bad ip")

func parsePlainAddr(raw string) (netip.Addr, error) {
	addr, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil || !addr.IsValid() || addr.Zone() != "" || addr.Is4In6() {
		return netip.Addr{}, errBadIP
	}
	return addr, nil
}

func addrInt(addr netip.Addr) *big.Int {
	if addr.Is4() {
		b := addr.As4()
		return new(big.Int).SetBytes(b[:])
	}
	b := addr.As16()
	return new(big.Int).SetBytes(b[:])
}

func intToAddr(n *big.Int, v4 bool) netip.Addr {
	if v4 {
		var b [4]byte
		n.FillBytes(b[:])
		return netip.AddrFrom4(b)
	}
	var b [16]byte
	n.FillBytes(b[:])
	return netip.AddrFrom16(b)
}

func summarizeSpans(spans []ipSpan, bits int) []string {
	if len(spans) == 0 {
		return nil
	}
	merged := mergeIPSpans(spans)
	var out []string
	for _, span := range merged {
		for _, prefix := range summarizeIPRange(span.start, span.end, bits) {
			out = append(out, prefix.String())
		}
	}
	return out
}

func mergeIPSpans(spans []ipSpan) []ipSpan {
	ordered := make([]ipSpan, len(spans))
	for i, span := range spans {
		ordered[i] = ipSpan{v4: span.v4, start: span.start, end: new(big.Int).Set(span.end)}
	}
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].start.Cmp(ordered[j].start) < 0
	})
	merged := []ipSpan{ordered[0]}
	for _, span := range ordered[1:] {
		last := &merged[len(merged)-1]
		next := new(big.Int).Add(last.end, big.NewInt(1))
		if span.start.Cmp(next) <= 0 {
			if span.end.Cmp(last.end) > 0 {
				last.end = span.end
			}
			continue
		}
		merged = append(merged, span)
	}
	return merged
}

func summarizeIPRange(start, end *big.Int, bits int) []netip.Prefix {
	one := big.NewInt(1)
	ip := new(big.Int).Set(start)
	endEx := new(big.Int).Add(end, one)
	var out []netip.Prefix
	for ip.Cmp(endEx) < 0 {
		nbits := trailingZeroBits(ip, bits)
		spanBits := new(big.Int).Sub(endEx, ip).BitLen() - 1
		if spanBits < nbits {
			nbits = spanBits
		}
		prefix, err := intToAddr(ip, bits == 32).Prefix(bits - nbits)
		if err != nil {
			break
		}
		out = append(out, prefix.Masked())
		ip = new(big.Int).Add(ip, new(big.Int).Lsh(one, uint(nbits)))
	}
	return out
}

func trailingZeroBits(n *big.Int, bits int) int {
	if n.Sign() == 0 {
		return bits
	}
	tz := int(n.TrailingZeroBits())
	if tz > bits {
		return bits
	}
	return tz
}
