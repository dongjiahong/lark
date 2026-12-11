//go:build !darwin

package app

func configurePopoverPanel(uintptr)                  {}
func positionPopoverAtCursor(uintptr, float64, float64) {}
func resizePopoverPreservingTop(uintptr, float64, float64) {}
