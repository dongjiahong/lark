//go:build darwin

package app

import "github.com/ebitengine/purego/objc"

type nsPoint struct{ X, Y float64 }
type nsSize struct{ W, H float64 }
type nsRect struct {
	Origin nsPoint
	Size   nsSize
}

func screenForPoint(pt nsPoint) (objc.ID, bool) {
	screens := objc.ID(objc.GetClass("NSScreen")).Send(objc.RegisterName("screens"))
	count := objc.Send[uint](screens, objc.RegisterName("count"))
	if count == 0 {
		return 0, false
	}
	target := screens.Send(objc.RegisterName("objectAtIndex:"), uint(0))
	for i := range count {
		sc := screens.Send(objc.RegisterName("objectAtIndex:"), i)
		f := objc.Send[nsRect](sc, objc.RegisterName("frame"))
		if pt.X >= f.Origin.X && pt.X <= f.Origin.X+f.Size.W &&
			pt.Y >= f.Origin.Y && pt.Y <= f.Origin.Y+f.Size.H {
			target = sc
			break
		}
	}
	return target, true
}

func clampToScreen(sc objc.ID, x, y, w, h float64) (float64, float64) {
	vis := objc.Send[nsRect](sc, objc.RegisterName("visibleFrame"))
	const margin = 8.0
	if x < vis.Origin.X+margin {
		x = vis.Origin.X + margin
	}
	if maxX := vis.Origin.X + vis.Size.W - w - margin; x > maxX {
		x = maxX
	}
	if y < vis.Origin.Y+margin {
		y = vis.Origin.Y + margin
	}
	if maxY := vis.Origin.Y + vis.Size.H - h - 6; y > maxY {
		y = maxY
	}
	return x, y
}

// configurePopoverPanel configures the mini window as a floating borderless
// panel that appears cleanly above regular windows on the active Space.
func configurePopoverPanel(handle uintptr) {
	if handle == 0 {
		return
	}
	win := objc.ID(handle)
	const floatingLevel = 3 // NSFloatingWindowLevel
	win.Send(objc.RegisterName("setLevel:"), floatingLevel)
	// Move to active space + transient + full-screen auxiliary.
	win.Send(objc.RegisterName("setCollectionBehavior:"), uint((1<<1)|(1<<3)|(1<<8)))
}

// positionPopoverAtCursor places the w×h mini window centered horizontally
// around the current mouse cursor on whichever display the cursor is currently
// on (works across multi-monitor setups), just below that display's menu bar.
func positionPopoverAtCursor(handle uintptr, w, h float64) {
	if handle == 0 {
		return
	}
	mouse := objc.Send[nsPoint](objc.ID(objc.GetClass("NSEvent")), objc.RegisterName("mouseLocation"))
	target, ok := screenForPoint(mouse)
	if !ok {
		return
	}
	vis := objc.Send[nsRect](target, objc.RegisterName("visibleFrame"))
	x, y := clampToScreen(target, mouse.X-w/2, vis.Origin.Y+vis.Size.H-h-6, w, h)
	r := nsRect{Origin: nsPoint{X: x, Y: y}, Size: nsSize{W: w, H: h}}
	objc.ID(handle).Send(objc.RegisterName("setFrame:display:"), r, true)
}

// popoverTopLeft returns the current top-left anchor of the mini window so
// pinned positions can be remembered across toggles.
func popoverTopLeft(handle uintptr) (float64, float64, bool) {
	if handle == 0 {
		return 0, 0, false
	}
	cur := objc.Send[nsRect](objc.ID(handle), objc.RegisterName("frame"))
	return cur.Origin.X, cur.Origin.Y + cur.Size.H, true
}

// positionPopoverAtTopLeft restores the mini window at a previously remembered
// top-left anchor, clamped safely inside the display's visible bounds.
func positionPopoverAtTopLeft(handle uintptr, x, top, w, h float64) {
	if handle == 0 {
		return
	}
	target, ok := screenForPoint(nsPoint{X: x + w/2, Y: top - h/2})
	if !ok {
		positionPopoverAtCursor(handle, w, h)
		return
	}
	cx, cy := clampToScreen(target, x, top-h, w, h)
	r := nsRect{Origin: nsPoint{X: cx, Y: cy}, Size: nsSize{W: w, H: h}}
	objc.ID(handle).Send(objc.RegisterName("setFrame:display:"), r, true)
}

// resizePopoverPreservingTop changes the mini window's height while keeping
// its top edge anchored in place, clamping to the display's bottom edge so
// expanding a drawer never pushes controls off-screen, with native animation.
func resizePopoverPreservingTop(handle uintptr, w, h float64, animate bool) {
	if handle == 0 {
		return
	}
	win := objc.ID(handle)
	cur := objc.Send[nsRect](win, objc.RegisterName("frame"))
	top := cur.Origin.Y + cur.Size.H
	x, newY := cur.Origin.X, top-h
	if target, ok := screenForPoint(nsPoint{X: cur.Origin.X + cur.Size.W/2, Y: cur.Origin.Y + cur.Size.H/2}); ok {
		x, newY = clampToScreen(target, x, newY, w, h)
	}
	r := nsRect{Origin: nsPoint{X: x, Y: newY}, Size: nsSize{W: w, H: h}}
	win.Send(objc.RegisterName("setFrame:display:animate:"), r, true, animate)
}

// cursorX returns the current horizontal mouse coordinate in global screen points.
func cursorX() (float64, bool) {
	mouse := objc.Send[nsPoint](objc.ID(objc.GetClass("NSEvent")), objc.RegisterName("mouseLocation"))
	return mouse.X, true
}
