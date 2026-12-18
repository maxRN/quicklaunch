package main

import (
	"flag"
	"log"
	"runtime"

	"github.com/progrium/darwinkit/macos/appkit"
	"github.com/progrium/darwinkit/macos/foundation"
	"github.com/progrium/darwinkit/objc"
)

const (
	width     = 540
	rowHeight = 48
	header    = 68
	maxRows   = 6
	inset     = 10
)

func rect(x, y, w, h float64) foundation.Rect {
	return foundation.Rect{
		Origin: foundation.Point{X: x, Y: y},
		Size:   foundation.Size{Width: w, Height: h},
	}
}

type row struct {
	view  appkit.View
	icon  appkit.ImageView
	title appkit.TextField
}

func glassContent(panel appkit.Panel) appkit.View {
	class := objc.GetClass("NSGlassEffectView")
	if class.Ptr() == nil {
		log.Fatal("Quicklaunch requires macOS 26 or newer")
	}
	glass := objc.Call[appkit.View](class, objc.Sel("new"))
	defer glass.Release()
	glass.SetFrame(panel.ContentView().Bounds())
	objc.Call[objc.Void](glass, objc.Sel("setCornerRadius:"), 30.0)
	content := appkit.NewViewWithFrame(glass.Bounds())
	content.SetAutoresizingMask(appkit.ViewWidthSizable | appkit.ViewHeightSizable)
	objc.Call[objc.Void](glass, objc.Sel("setContentView:"), content)
	panel.SetOpaque(false)
	panel.SetBackgroundColor(appkit.Color_ClearColor())
	panel.SetContentView(glass)
	return content
}

func symbol(parent appkit.View, name string) appkit.ImageView {
	icon := appkit.NewImageView()
	icon.SetImage(appkit.Image_ImageWithSystemSymbolNameAccessibilityDescription(name, ""))
	icon.SetImageScaling(appkit.ImageScaleProportionallyUpOrDown)
	icon.SetContentTintColor(appkit.Color_SecondaryLabelColor())
	parent.AddSubview(icon)
	return icon
}

func newRow(parent appkit.View) row {
	view := appkit.NewView()
	view.SetWantsLayer(true)
	view.Layer().SetCornerRadius(20)
	icon := appkit.NewImageViewWithFrame(rect(12, 8, 32, 32))
	title := appkit.NewLabel("")
	title.SetFont(appkit.Font_SystemFontOfSize(16))
	title.SetFrame(rect(56, 13, width-128, 22))
	view.AddSubview(icon)
	view.AddSubview(title)
	parent.AddSubview(view)
	return row{view, icon, title}
}

func main() {
	runtime.LockOSThread()
	background := flag.Bool("background", false, "Start hidden without toggling an existing window")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatalf("Unexpected argument: %s", flag.Arg(0))
	}
	listener := toggleSocket(*background)
	if listener == nil {
		return
	}
	defer listener.Close()
	objc.WithAutoreleasePool(func() {
		app := appkit.Application_SharedApplication()
		app.SetActivationPolicy(appkit.ApplicationActivationPolicyAccessory)
		app.FinishLaunching()
		workspace := appkit.Workspace_SharedWorkspace()
		style := appkit.WindowStyleMaskTitled | appkit.WindowStyleMaskFullSizeContentView | appkit.WindowStyleMaskNonactivatingPanel
		panel := appkit.NewPanelWithContentRectStyleMaskBackingDefer(rect(0, 0, width, header+maxRows*rowHeight+inset), style, appkit.BackingStoreBuffered, false)
		panel.SetTitlebarAppearsTransparent(true)
		panel.SetTitleVisibility(appkit.WindowTitleHidden)
		panel.SetTitlebarSeparatorStyle(appkit.TitlebarSeparatorStyleNone)
		panel.SetLevel(appkit.FloatingWindowLevel)
		panel.SetCollectionBehavior(appkit.WindowCollectionBehaviorMoveToActiveSpace | appkit.WindowCollectionBehaviorFullScreenAuxiliary)
		panel.SetMovable(false)
		panel.SetAnimationBehavior(appkit.WindowAnimationBehaviorNone)
		content := glassContent(panel)

		magnifier := symbol(content, "magnifyingglass")
		input := appkit.NewTextField()
		input.SetBezeled(false)
		input.SetDrawsBackground(false)
		input.SetFocusRingType(appkit.FocusRingTypeNone)
		input.SetFont(appkit.Font_SystemFontOfSize(23))
		input.SetPlaceholderString("Search applications")
		input.SetUsesSingleLineMode(true)
		content.AddSubview(input)

		var rows [maxRows]row
		for i := range rows {
			rows[i] = newRow(content)
		}
		enter := symbol(content, "return")
		var apps, results []application
		query := ""
		selected := 0
		draw := func() {
			count := min(len(rows), max(1, len(results)))
			height := float64(header + count*rowHeight + inset)
			frame := panel.Frame()
			frame.Origin.Y += frame.Size.Height - height
			frame.Size.Height = height
			panel.SetFrameDisplay(frame, false)
			magnifier.SetFrame(rect(25, height-47, 26, 26))
			input.SetFrame(rect(64, height-50, width-88, 32))
			enter.SetHidden(len(results) == 0)
			start := max(0, selected-count+1)
			for i, r := range rows {
				r.view.SetHidden(i >= count)
				if i >= count {
					continue
				}
				y := float64(inset + (count-1-i)*rowHeight)
				r.view.SetFrame(rect(inset, y, width-2*inset, rowHeight))
				r.view.Layer().SetBackgroundColor(appkit.Color_ClearColor().CGColor())
				r.title.SetTextColor(appkit.Color_LabelColor())
				r.icon.SetHidden(len(results) == 0)
				if len(results) == 0 {
					r.title.SetStringValue("No matching applications")
					r.title.SetTextColor(appkit.Color_SecondaryLabelColor())
					continue
				}
				item := results[start+i]
				r.title.SetStringValue(item.name)
				r.icon.SetImage(workspace.IconForFile(item.path))
				if start+i == selected {
					r.view.Layer().SetBackgroundColor(appkit.Color_ControlAccentColor().ColorWithAlphaComponent(0.21).CGColor())
					enter.SetFrame(rect(width-48, y+15, 18, 18))
				}
			}
		}
		panel.SetInitialFirstResponder(input)
		toggle := func() {
			if panel.IsVisible() {
				panel.OrderOut(panel)
				return
			}
			input.AbortEditing()
			input.SetStringValue("")
			query = ""
			apps = applications()
			results = apps
			selected = 0
			draw()
			panel.Center()
			panel.MakeKeyAndOrderFront(panel)
			panel.MakeFirstResponder(input)
		}
		if !*background {
			toggle()
		}
		go listen(listener, toggle)
		next := func() {
			event := app.NextEventMatchingMaskUntilDateInModeDequeue(appkit.EventMaskAny, foundation.Date_DistantFuture(), foundation.DefaultRunLoopMode, true)
			key := ""
			if event.Type() == appkit.EventTypeKeyDown && panel.IsKeyWindow() {
				key = event.CharactersIgnoringModifiers()
				const modifiers = appkit.EventModifierFlagControl | appkit.EventModifierFlagShift | appkit.EventModifierFlagCommand | appkit.EventModifierFlagOption
				flags := objc.Call[appkit.EventModifierFlags](event, objc.Sel("modifierFlags"))
				switch flags & modifiers {
				case appkit.EventModifierFlagControl:
					key = "ctrl+" + key
				case appkit.EventModifierFlagCommand:
					key = "cmd+" + key
				}
			}
			switch key {
			case "\uf701", "ctrl+j", "ctrl+n":
				if selected+1 < len(results) {
					selected++
				}
			case "\uf700", "ctrl+k", "ctrl+p":
				selected = max(0, selected-1)
			case "cmd+q":
				app.Terminate(panel)
				return
			case "\x1b", "cmd+w":
				panel.OrderOut(panel)
				return
			case "\r", "\x03":
				if len(results) == 0 {
					return
				}
				path := results[selected].path
				panel.OrderOut(panel)
				if !workspace.OpenURL(foundation.URL_FileURLWithPath(path)) {
					log.Fatalf("Cannot open %s", path)
				}
				return
			default:
				if key == "ctrl+w" {
					objc.Call[objc.Void](input.CurrentEditor(), objc.Sel("deleteWordBackward:"), input)
				} else {
					app.SendEvent(event)
				}
				app.UpdateWindows()
				if !panel.IsKeyWindow() {
					if panel.IsVisible() {
						panel.OrderOut(panel)
					}
					return
				}
				if input.StringValue() == query {
					return
				}
				query = input.StringValue()
				results = search(apps, query)
				selected = 0
			}
			draw()
		}
		for {
			objc.WithAutoreleasePool(next)
		}
	})
}
