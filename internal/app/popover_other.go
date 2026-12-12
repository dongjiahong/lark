//go:build !darwin

package app

func configurePopoverPanel(uintptr)                                 {}
func positionPopoverAtCursor(uintptr, float64, float64)             {}
func popoverTopLeft(uintptr) (float64, float64, bool)               { return 0, 0, false }
func positionPopoverAtTopLeft(uintptr, float64, float64, float64, float64) {}
func resizePopoverPreservingTop(uintptr, float64, float64, bool)           {}
func cursorX() (float64, bool)                                             { return 0, false }
