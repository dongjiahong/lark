//go:build darwin

package app

import "github.com/ebitengine/purego/objc"

type nsPoint struct{ X, Y float64 }
type nsSize struct{ W, H float64 }
type nsRect struct {
	Origin nsPoint
	Size   nsSize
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

	screens := objc.ID(objc.GetClass("NSScreen")).Send(objc.RegisterName("screens"))
	count := objc.Send[uint](screens, objc.RegisterName("count"))
	if count == 0 {
		return
	}
	target := screens.Send(objc.RegisterName("objectAtIndex:"), uint(0))
	for i := range count {
		sc := screens.Send(objc.RegisterName("objectAtIndex:"), i)
		f := objc.Send[nsRect](sc, objc.RegisterName("frame"))
		if mouse.X >= f.Origin.X && mouse.X <= f.Origin.X+f.Size.W &&
			mouse.Y >= f.Origin.Y && mouse.Y <= f.Origin.Y+f.Size.H {
			target = sc
			break
		}
	}

	vis := objc.Send[nsRect](target, objc.RegisterName("visibleFrame"))
	const margin = 8.0
	x := mouse.X - w/2
	if x < vis.Origin.X+margin {
		x = vis.Origin.X + margin
	}
	if maxX := vis.Origin.X + vis.Size.W - w - margin; x > maxX {
		x = maxX
	}
	y := vis.Origin.Y + vis.Size.H - h - 6
	r := nsRect{Origin: nsPoint{X: x, Y: y}, Size: nsSize{W: w, H: h}}
	objc.ID(handle).Send(objc.RegisterName("setFrame:display:"), r, true)
}

// resizePopoverPreservingTop changes the mini window's height while keeping
// its top edge anchored in place (so expanding/collapsing the queue drawer
// grows downward smoothly without jumping).
func resizePopoverPreservingTop(handle uintptr, w, h float64) {
	if handle == 0 {
		return
	}
	win := objc.ID(handle)
	cur := objc.Send[nsRect](win, objc.RegisterName("frame"))
	top := cur.Origin.Y + cur.Size.H
	newY := top - h
	r := nsRect{Origin: nsPoint{X: cur.Origin.X, Y: newY}, Size: nsSize{W: w, H: h}}
	win.Send(objc.RegisterName("setFrame:display:animate:"), r, true, false)
}
