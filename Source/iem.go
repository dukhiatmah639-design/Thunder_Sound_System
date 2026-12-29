package main

// Negative headroom, no loudness processing. Values are dB at the five visible bands.
var earMixes = [][9]int{
	{-5, 4, -2, 0, 2, 1, 0, 0, 6},
	{-5, 0, -3, 1, 4, 1, 0, 0, 6},
	{-6, 5, 1, 0, -1, -2, 0, 0, 6},
	{-6, 0, 0, 0, 0, 0, 0, 0, 6},
	{0, 0, 0, 0, 0, 0, 0, 0, 6},
}

func usbIndex(list []output) int {
	for i, o := range list {
		if o.active && isAB13X(o) {
			return i
		}
	}
	return -1
}
