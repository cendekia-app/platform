package application

// Every card has the same 31-byte payload. QR version 2-L fits it in one
// Reed-Solomon block with 34 data bytes, 10 check bytes and 7 remainder bits.
const side = 25

type symbol [side][side]bool

func cardWords(code string) [44]byte {
	var payload [31]byte
	copy(payload[:], "CDK1:")
	copy(payload[5:], code)
	return symbolWords(payload)
}

func symbolWords(payload [31]byte) [44]byte {
	var words [44]byte
	// Byte mode (0100), length 31, then data and a four-bit terminator.
	words[0], words[1] = 0x41, 0xf0
	for i, c := range payload {
		words[i+1] |= c >> 4
		words[i+2] = c << 4
	}
	words[33] = 0xec
	// Coefficients of the degree-10 QR generator, highest term omitted.
	generator := [10]byte{216, 194, 159, 111, 199, 94, 95, 113, 157, 193}
	parity := words[34:]
	for _, v := range words[:34] {
		factor := v ^ parity[0]
		copy(parity, parity[1:])
		parity[9] = 0
		for i, g := range generator {
			parity[i] ^= qrProduct(g, factor)
		}
	}
	return words
}

func qrProduct(x, y byte) byte {
	var p byte
	for y != 0 {
		if y&1 != 0 {
			p ^= x
		}
		high := x&128 != 0
		x <<= 1
		if high {
			x ^= 0x1d
		}
		y >>= 1
	}
	return p
}

func cardSymbol(code string) symbol {
	return makeSymbol(cardWords(code))
}

func makeSymbol(words [44]byte) symbol {
	var dark, reserved symbol
	set := func(x, y int, on bool) {
		if x >= 0 && y >= 0 && x < side && y < side {
			dark[y][x], reserved[y][x] = on, true
		}
	}
	for i := range side {
		set(6, i, i%2 == 0)
		set(i, 6, i%2 == 0)
	}
	drawMarkers(set)
	drawFormat(set)
	fillSymbol(&dark, &reserved, words)
	return dark
}

func drawMarkers(set func(int, int, bool)) {
	for _, center := range [][2]int{{3, 3}, {21, 3}, {3, 21}, {18, 18}} {
		alignment := center[0] == 18
		radius := 4
		if alignment {
			radius = 2
		}
		for y := -radius; y <= radius; y++ {
			for x := -radius; x <= radius; x++ {
				d := max(x, -x, y, -y)
				on := d == 3 || d < 2
				if alignment {
					on = d != 1
				}
				set(center[0]+x, center[1]+y, on)
			}
		}
	}
}

func drawFormat(set func(int, int, bool)) {
	// The two copies of the format word encode level L, mask 0.
	for i := range 15 {
		on := 0x77c4&(1<<i) != 0
		switch {
		case i < 6:
			set(8, i, on)
		case i < 8:
			set(8, i+1, on)
		case i == 8:
			set(7, 8, on)
		default:
			set(14-i, 8, on)
		}
		if i < 8 {
			set(24-i, 8, on)
		} else {
			set(8, 10+i, on)
		}
	}
	set(8, 17, true)
}

func fillSymbol(dark, reserved *symbol, words [44]byte) {
	bit, up := 0, true
	for right := 24; right > 0; right -= 2 {
		if right == 6 {
			right--
		}
		for i := range side {
			y := i
			if up {
				y = 24 - i
			}
			for x := right; x >= right-1; x-- {
				if reserved[y][x] {
					continue
				}
				on := bit < 352 && words[bit/8]&(128>>(bit%8)) != 0
				dark[y][x] = on != ((x+y)%2 == 0)
				bit++
			}
		}
		up = !up
	}
}
