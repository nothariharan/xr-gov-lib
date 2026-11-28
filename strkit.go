// Package strkit pads, wraps and trims strings.
package strkit

import "strings"

// KitPad pads s on the left to width n.
func KitPad(s string, n int) string {
	for len(s) < n {
		s = " " + s
	}
	return s
}

// KitWrap wraps s in brackets.
func KitWrap(s string) string { return "[" + s + "]" }

// KitTrim trims spaces.
func KitTrim(s string) string { return strings.TrimSpace(s) }
