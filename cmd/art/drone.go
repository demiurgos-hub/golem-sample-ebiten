package main

// Porcelain inspection pod with twin brass service arms and a blue optic.
// Local +X points along the scanner.
func drone() canvas {
	a := newCanvas(36, 32)
	const blue rgb = 0x65ceff
	const enamel rgb = 0x2765a1
	for _, side := range []int{-1, 1} {
		y := 16 + side*11
		a.bevel(9, y-2, 17, 5, gold, brass, shade)
		a.box(20, y-1, 8, 2, iron)
		a.disc(12, y, 4, dark)
		a.disc(12, y, 3, paint)
		a.disc(12, y, 2, brass)
		a.dot(12, y-1, cream)
		// Open-ended wrench.
		a.disc(27, y, 4, dark)
		a.disc(27, y, 3, cream)
		a.box(27, y-1, 6, 3, iron)
		a.box(28, y-1, 6, 3, dark)
		a.box(26, y+2, 4, 1, brass)
	}
	a.bevel(2, 11, 9, 11, paint, iron, dark)
	a.bevel(4, 10, 5, 13, gold, brass, shade)
	a.box(2, 13, 2, 7, blue)
	a.box(1, 15, 2, 3, cream)
	a.disc(16, 16, 11, dark)
	a.disc(16, 16, 10, shade)
	a.disc(16, 15, 9, 0xc0ad8e)
	a.disc(17, 14, 8, cream)
	a.bevel(12, 7, 5, 18, blue, enamel, 0x214561)
	a.bevel(20, 11, 9, 11, gold, brass, shade)
	a.disc(21, 16, 8, iron)
	a.disc(21, 16, 6, enamel)
	a.disc(22, 16, 4, blue)
	a.disc(23, 16, 2, cream)
	a.box(19, 12, 3, 1, cream)
	a.box(9, 14, 2, 5, teal)
	return a
}
