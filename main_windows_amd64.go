// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
// Windows x64 native host for Audible, no build tools needed at runtime.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user                       = syscall.NewLazyDLL("user32.dll")
	gdi                        = syscall.NewLazyDLL("gdi32.dll")
	kernel                     = syscall.NewLazyDLL("kernel32.dll")
	ole                        = syscall.NewLazyDLL("ole32.dll")
	hwnd, env                  uintptr
	browser, player            view
	root, data                 string
	volume                     = 80
	muted                      = false
	dark                       = true
	tab                        = "Home"
	last                       = "Home"
	startup                    = "LastTab"
	browserTab                 = "Home"
	showPlayer                 = false
	pending                    = false
	closing                    = false
	status                     = "Starting WebView2…"
	audioStatus                = "Waiting for playback"
	font, largeFont, smallFont uintptr
	width, height              int32 = 1100, 720
	dragging                         = false
	ready                            = false
	ticks                            = 0
	loader                     *syscall.DLL
	home, library              = storefront("en")
)

var miniTitle = "Audible player"
var miniPlayback miniState
var miniPending bool
var miniEpoch uint64
var miniFailure bool

func resetMini() {
	miniEpoch++
	miniPlayback = miniState{}
	miniPending = false
	miniFailure = false
}

// ExecuteScript is asynchronous. Ignore callbacks from an earlier player.
// The only targets are the active Audible player and its official controls.
func updateMini(action string) {
	if player.core == 0 || closing || miniPending {
		return
	}
	core, epoch := player.core, miniEpoch
	miniPending = true
	h := newHandler("49511172-cc67-4bca-9923-137112f4c4cc", func(hr, result uintptr) uintptr {
		if closing || player.core != core || miniEpoch != epoch {
			return 0
		}
		miniPending = false
		var state miniState
		valid := false
		if !failed(hr) && result != 0 {
			chars := make([]uint16, 0, 256)
			for i := 0; i < 8192; i++ {
				ch := *(*uint16)(unsafe.Pointer(result + uintptr(i*2)))
				if ch == 0 {
					break
				}
				chars = append(chars, ch)
			}
			raw := syscall.UTF16ToString(chars)
			valid = strings.HasPrefix(raw, "{") && json.Unmarshal([]byte(raw), &state) == nil
		}
		old := miniPlayback
		if valid {
			miniPlayback = state
		} else {
			miniPlayback = miniState{}
		}
		oldFailure := miniFailure
		if action != "" {
			miniFailure = !valid || !state.Sent
		} else if valid && state.Toggle {
			miniFailure = false
		}
		if old != miniPlayback || oldFailure != miniFailure {
			redraw()
		}
		return 0
	})
	hr := method(core, 29, uintptr(unsafe.Pointer(w(miniScript(action, showPlayer && dark)))), h)
	rel(h)
	if failed(hr) {
		miniPending = false
		miniPlayback = miniState{}
		miniFailure = true
		redraw()
	}
}

type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }
type view struct{ controller, core uintptr }
type message struct {
	H       uintptr
	M       uint32
	W, L    uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type wc struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Class                        *uint16
	SmallIcon                          uintptr
}
type paint struct {
	DC                 uintptr
	Erase              int32
	Rect               rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}

func w(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}

//go:uintptrescapes
func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(a...)
	return r
}

//go:uintptrescapes
func method(o uintptr, i int, a ...uintptr) uintptr {
	if o == 0 {
		return 0x80004003
	}
	vt := *(*uintptr)(unsafe.Pointer(o))
	fn := *(*uintptr)(unsafe.Pointer(vt + uintptr(i)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{o}, a...)...)
	return r
}
func failed(hr uintptr) bool { return int32(hr) < 0 }
func rel(o uintptr) {
	if o != 0 {
		method(o, 2)
	}
}
func add(o uintptr) {
	if o != 0 {
		method(o, 1)
	}
}
func b(v bool) uintptr {
	if v {
		return 1
	}
	return 0
}
func guid(s string) syscall.GUID {
	var g syscall.GUID
	call(ole, "CLSIDFromString", uintptr(unsafe.Pointer(w("{"+s+"}"))), uintptr(unsafe.Pointer(&g)))
	return g
}
func qi(o uintptr, id string) uintptr {
	g := guid(id)
	var out uintptr
	if failed(method(o, 0, uintptr(unsafe.Pointer(&g)), uintptr(unsafe.Pointer(&out)))) {
		return 0
	}
	return out
}
func stringOut(o uintptr, i int) string {
	var q *uint16
	if failed(method(o, i, uintptr(unsafe.Pointer(&q)))) || q == nil {
		return ""
	}
	a := make([]uint16, 0, 256)
	for j := 0; j < 32768; j++ {
		v := *(*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(q)) + uintptr(j*2)))
		if v == 0 {
			break
		}
		a = append(a, v)
	}
	call(ole, "CoTaskMemFree", uintptr(unsafe.Pointer(q)))
	return syscall.UTF16ToString(a)
}
func alert(s string) {
	call(user, "MessageBoxW", hwnd, uintptr(unsafe.Pointer(w(s))), uintptr(unsafe.Pointer(w("Audible"))), 0x30)
}

// Show credits and let the user inspect the licenses without leaving the app.
func showAbout() {
	caption := "Audible Desktop — " + tr("About")
	info := "Audible Desktop " + appVersion + "\n\n" + tr("Created by") + " " + projectAuthor + "\n" + tr("Unofficial app") + "\nMIT License\n\n" + tr("Show license notices?")
	result := call(user, "MessageBoxW", hwnd, uintptr(unsafe.Pointer(w(info))), uintptr(unsafe.Pointer(w(caption))), 0x44)
	if result != 6 {
		return
	}
	call(user, "MessageBoxW", hwnd, uintptr(unsafe.Pointer(w(projectLicense))), uintptr(unsafe.Pointer(w("MIT License"))), 0x40)
	call(user, "MessageBoxW", hwnd, uintptr(unsafe.Pointer(w(goLicense))), uintptr(unsafe.Pointer(w("Go — BSD 3-Clause"))), 0x40)
	call(user, "MessageBoxW", hwnd, uintptr(unsafe.Pointer(w(goPatents))), uintptr(unsafe.Pointer(w("Go — Patent Notice"))), 0x40)
}

func log(s string) {
	if data == "" {
		return
	}
	f, e := os.OpenFile(filepath.Join(data, "portable.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e == nil {
		fmt.Fprintln(f, s)
		f.Close()
	}
}
func errorHR(s string, hr uintptr) {
	status = fmt.Sprintf("%s (0x%08X)", tr(s), uint32(hr))
	log(status)
	redraw()
}
func readPrefs() {
	a, e := os.ReadFile(filepath.Join(data, "preferences.txt"))
	if e != nil {
		return
	}
	s := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(a), "\r", "")), "\n")
	if len(s) > 0 {
		if v, e := strconv.Atoi(strings.TrimPrefix(s[0], "\ufeff")); e == nil {
			volume = clamp(v)
		}
	}
	if len(s) > 1 {
		muted = s[1] == "1"
	}
	if len(s) > 2 {
		dark = s[2] != "0"
	}
	if len(s) > 3 && (s[3] == "Home" || s[3] == "Library" || s[3] == "Options") {
		last = s[3]
	}
	if len(s) > 4 && (s[4] == "Home" || s[4] == "Library" || s[4] == "LastTab") {
		startup = s[4]
	}
	if len(s) > 5 && validLanguage(s[5]) {
		language = s[5]
	}
	home, library = storefront(language)
}
func save() {
	s := fmt.Sprintf("%d\n%d\n%d\n%s\n%s\n%s\n", volume, b(muted), b(dark), last, startup, language)
	if e := os.WriteFile(filepath.Join(data, "preferences.txt"), []byte(s), 0600); e != nil {
		log(e.Error())
	}
}
func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// COM handlers use native-allocated memory for the interface pointer. Go closures are retained separately.
type handler struct {
	id   syscall.GUID
	fn   func(uintptr, uintptr) uintptr
	refs int
}

var handlers = map[uintptr]*handler{}
var vt [4]uintptr
var unknown syscall.GUID

func initHandlers() {
	unknown = guid("00000000-0000-0000-c000-000000000046")
	vt = [4]uintptr{syscall.NewCallback(func(t, i, o uintptr) uintptr {
		if o == 0 || i == 0 {
			return 0x80004003
		}
		h := handlers[t]
		*(*uintptr)(unsafe.Pointer(o)) = 0
		if h != nil {
			g := *(*syscall.GUID)(unsafe.Pointer(i))
			if g == unknown || g == h.id {
				*(*uintptr)(unsafe.Pointer(o)) = t
				h.refs++
				return 0
			}
		}
		return 0x80004002
	}), syscall.NewCallback(func(t uintptr) uintptr {
		if h := handlers[t]; h != nil {
			h.refs++
			return uintptr(h.refs)
		}
		return 0
	}), syscall.NewCallback(func(t uintptr) uintptr {
		if h := handlers[t]; h != nil {
			h.refs--
			if h.refs <= 0 {
				delete(handlers, t)
				call(ole, "CoTaskMemFree", t)
				return 0
			}
			return uintptr(h.refs)
		}
		return 0
	}), syscall.NewCallback(func(t, a, z uintptr) uintptr {
		if h := handlers[t]; h != nil {
			return h.fn(a, z)
		}
		return 0
	})}
}
func newHandler(id string, f func(uintptr, uintptr) uintptr) uintptr {
	t := call(ole, "CoTaskMemAlloc", 8)
	if t == 0 {
		return 0
	}
	*(*uintptr)(unsafe.Pointer(t)) = uintptr(unsafe.Pointer(&vt[0]))
	handlers[t] = &handler{guid(id), f, 1}
	return t
}
func event(o uintptr, i int, id string, f func(uintptr, uintptr) uintptr) {
	h := newHandler(id, f)
	var token int64
	hr := method(o, i, h, uintptr(unsafe.Pointer(&token)))
	rel(h)
	if failed(hr) {
		log(fmt.Sprintf("event %d: %08X", i, uint32(hr)))
	}
}
func trusted(s string) bool {
	if s == "about:blank" || s == "" {
		return true
	}
	u, e := url.Parse(s)
	if e != nil || u.Scheme != "https" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	for _, d := range []string{"audible.ca", "audible.com", "amazon.ca", "amazon.com"} {
		if h == d || strings.HasSuffix(h, "."+d) {
			return true
		}
	}
	return false
}
func closeView(v *view) {
	if v.controller != 0 {
		method(v.controller, 24)
		rel(v.core)
		rel(v.controller)
	}
	*v = view{}
}
func navigate(v view, s string) {
	if v.core != 0 && trusted(s) {
		method(v.core, 5, uintptr(unsafe.Pointer(w(s))))
	}
}
func setup(v view, secondary bool) {
	var settings uintptr
	if !failed(method(v.core, 3, uintptr(unsafe.Pointer(&settings)))) && settings != 0 {
		method(settings, 6, 0)
		method(settings, 12, 0)
		method(settings, 16, 0)
		rel(settings)
	}
	event(v.core, 7, "9adbe429-f36d-432b-9ddc-f8881fbd76e3", func(_, a uintptr) uintptr {
		u := stringOut(a, 3)
		if !trusted(u) {
			method(a, 8, 1)
			status = "External link blocked"
			redraw()
		}
		return 0
	})
	event(v.core, 15, "d33a35bf-1c49-4f98-93ab-006e0533fe1c", func(_, a uintptr) uintptr {
		if closing {
			return 0
		}
		theme(v)
		layout()
		if !secondary {
			trackTab()
		}
		var success int32
		method(a, 3, uintptr(unsafe.Pointer(&success)))
		if success == 0 {
			status = "Loading interrupted — try again with ↻"
		} else {
			status = ""
		}
		redraw()
		return 0
	})
	event(v.core, 44, "d4c185fe-c81c-4989-97af-2d3fa7ab5651", func(_, a uintptr) uintptr {
		if closing || pending || !trusted(stringOut(a, 3)) {
			method(a, 6, 1)
			return 0
		}
		if secondary {
			method(a, 6, 1)
			u := stringOut(a, 3)
			if u != "" && u != "about:blank" {
				navigate(browser, u)
				showPlayer = false
				layout()
			}
			return 0
		}
		var deferObj uintptr
		if failed(method(a, 9, uintptr(unsafe.Pointer(&deferObj)))) || deferObj == 0 {
			method(a, 6, 1)
			return 0
		}
		add(a)
		pending = true
		createView(true, func(v2 view, hr uintptr) {
			pending = false
			if !failed(hr) && v2.core != 0 && !closing {
				old := player
				if !failed(method(a, 4, v2.core)) {
					method(a, 6, 1)
					player = v2
					resetMini()
					miniTitle = "Audible player"
					showPlayer = true
					layout()
					if old.controller != 0 {
						closeView(&old)
					}
				} else {
					method(a, 6, 1)
					closeView(&v2)
					errorHR("Could not open player", hr)
				}
			} else {
				method(a, 6, 1)
				if v2.controller != 0 {
					closeView(&v2)
				}
				if !closing {
					errorHR("Could not create player", hr)
				}
			}
			method(deferObj, 3)
			rel(deferObj)
			rel(a)
			redraw()
		})
		return 0
	})
	if secondary {
		event(v.core, 59, "5c19e9e0-092f-486b-affa-ca8231913039", func(sender, _ uintptr) uintptr {
			if player.core == sender {
				call(user, "PostMessageW", hwnd, 0x8001, 0, 0)
			}
			return 0
		})
	}
}
func createView(secondary bool, done func(view, uintptr)) {
	h := newHandler("6c4819f3-c9b7-4260-8127-c9f5bde7f68c", func(hr, c uintptr) uintptr {
		if failed(hr) || c == 0 {
			if c == 0 && !failed(hr) {
				hr = 0x80004005
			}
			done(view{}, hr)
			return 0
		}
		add(c)
		var core uintptr
		hr = method(c, 25, uintptr(unsafe.Pointer(&core)))
		if failed(hr) || core == 0 {
			method(c, 24)
			rel(c)
			done(view{}, 0x80004005)
			return 0
		}
		v := view{c, core}
		method(c, 4, 0)
		setup(v, secondary)
		done(v, 0)
		return 0
	})
	hr := method(env, 3, hwnd, h)
	rel(h)
	if failed(hr) {
		done(view{}, hr)
	}
}
func trackTab() {
	if browser.core == 0 {
		return
	}
	s := stringOut(browser.core, 4)
	u, e := url.Parse(s)
	if e != nil || !strings.Contains(u.Hostname(), "audible.") || strings.Contains(u.Path, "signin") {
		return
	}
	browserTab = "Home"
	if strings.Contains(u.Path, "/library") {
		browserTab = "Library"
	}
	if tab != "Options" {
		tab = browserTab
		last = tab
		save()
	}
}
func theme(v view) {
	if v.core == 0 {
		return
	}
	s := stringOut(v.core, 4)
	enabled := dark && strings.Contains(s, "audible.") && !strings.Contains(s, "signin")
	args := "{\"enabled\":false}"
	if enabled {
		args = "{\"enabled\":true}"
	}
	h := newHandler("5c4889f0-5ef6-4c5a-952c-d8f1b92d0574", func(_, _ uintptr) uintptr { return 0 })
	method(v.core, 36, uintptr(unsafe.Pointer(w("Emulation.setAutoDarkModeOverride"))), uintptr(unsafe.Pointer(w(args))), h)
	rel(h)
}
func startWeb() {
	h := newHandler("4e8a3389-c9d8-4bd2-b6b5-124fee6cc14d", func(hr, e uintptr) uintptr {
		if failed(hr) || e == 0 {
			if e == 0 && !failed(hr) {
				hr = 0x80004005
			}
			errorHR("WebView2 did not start", hr)
			return 0
		}
		if closing {
			return 0
		}
		env = e
		add(e)
		createView(false, func(v view, hr uintptr) {
			if failed(hr) {
				errorHR("Could not create WebView2 window", hr)
				return
			}
			browser = v
			ready = true
			last = tab
			save()
			status = ""
			if tab == "Library" {
				browserTab = "Library"
			}
			u := home
			if browserTab == "Library" {
				u = library
			}
			navigate(browser, u)
			layout()
		})
		return 0
	})
	profile := filepath.Join(data, "WebView2")
	_ = os.Setenv("WEBVIEW2_USER_DATA_FOLDER", profile)
	var hr uintptr = 0x80070002
	// Prefer the official loader if present alongside this executable or a prior dist build.
	for _, f := range []string{filepath.Join(root, "WebView2Loader.dll"), filepath.Join(root, "dist", "WebView2Loader.dll")} {
		if _, e := os.Stat(f); e != nil {
			continue
		}
		d, e := syscall.LoadDLL(f)
		if e != nil {
			continue
		}
		fn, e := d.FindProc("CreateCoreWebView2EnvironmentWithOptions")
		if e == nil {
			loader = d
			log("Official WebView2 loader: " + f)
			hr, _, _ = fn.Call(0, uintptr(unsafe.Pointer(w(profile))), 0, h)
			break
		}
		d.Release()
	}
	if loader == nil {
		path := findRuntime()
		if path != "" {
			handle := call(kernel, "LoadLibraryExW", uintptr(unsafe.Pointer(w(path))), 0, 8)
			if handle != 0 {
				d := &syscall.DLL{Name: path, Handle: syscall.Handle(handle)}
				fn, e := d.FindProc("CreateWebViewEnvironmentWithOptionsInternal")
				if e == nil {
					loader = d
					log("Installed WebView2 runtime: " + path)
					hr, _, _ = fn.Call(1, 0, uintptr(unsafe.Pointer(w(profile))), 0, h)
				} else {
					d.Release()
				}
			}
		}
	}
	rel(h)
	if failed(hr) {
		errorHR("Microsoft Edge WebView2 Runtime unavailable", hr)
		alert(tr("Install or repair the official Microsoft Edge WebView2 Runtime and restart Audible Desktop."))
	}
}
func versionKey(path string) uint64 {
	v := strings.Split(filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(path)))), ".")
	var key uint64
	for _, s := range v {
		n, _ := strconv.Atoi(s)
		key = (key << 16) | uint64(n&65535)
	}
	return key
}
func findRuntime() string {
	var paths []string
	for _, dir := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if dir == "" {
			continue
		}
		m, _ := filepath.Glob(filepath.Join(dir, "Microsoft", "EdgeWebView", "Application", "*", "EBWebView", "x64", "EmbeddedBrowserWebView.dll"))
		paths = append(paths, m...)
	}
	sort.Slice(paths, func(i, j int) bool { return versionKey(paths[i]) > versionKey(paths[j]) })
	if len(paths) > 0 {
		return paths[0]
	}
	return ""
}
func selectTab(t string) {
	if pending {
		return
	}
	showPlayer = false
	tab = t
	last = t
	save()
	if t != "Options" && t != browserTab {
		browserTab = t
		if t == "Library" {
			navigate(browser, library)
		} else {
			navigate(browser, home)
		}
	}
	layout()
}
func redraw() {
	if hwnd != 0 {
		call(user, "InvalidateRect", hwnd, 0, 0)
	}
}
func layout() {
	if hwnd == 0 || closing {
		return
	}
	var r rect
	call(user, "GetClientRect", hwnd, uintptr(unsafe.Pointer(&r)))
	if r.R <= 0 || r.B <= 0 {
		return
	}
	width = r.R
	height = r.B
	side = adaptiveSidebar(width)
	bottom := height
	if player.core != 0 && !showPlayer {
		bottom -= miniH
	}
	if bottom < top+12 {
		bottom = top + 12
	}
	r = rect{side + 18, top + 10, width - 18, bottom - 10}
	if browser.controller != 0 {
		method(browser.controller, 6, uintptr(unsafe.Pointer(&r)))
		applyFit(browser, r, false)
		method(browser.controller, 4, b(!showPlayer && tab != "Options"))
	}
	if player.controller != 0 {
		pr := rect{side + 18, top + 10, width - 18, height - playerVolumeH - 10}
		method(player.controller, 6, uintptr(unsafe.Pointer(&pr)))
		applyFit(player, pr, true)
		method(player.controller, 4, b(showPlayer))
	}
	redraw()
}

// ICoreWebView2Controller get/put_ZoomFactor slots 7 and 8.
// Go's Windows amd64 syscall trampoline mirrors floating-point bits into XMM.
func applyFit(v view, r rect, isPlayer bool) {
	if v.controller == 0 {
		return
	}
	target := fitZoom(r.R-r.L, r.B-r.T, isPlayer)
	var current float64
	if !failed(method(v.controller, 7, uintptr(unsafe.Pointer(&current)))) && math.Abs(current-target) < 0.005 {
		return
	}
	hr := method(v.controller, 8, uintptr(math.Float64bits(target)))
	if failed(hr) {
		log(fmt.Sprintf("Adaptive zoom: 0x%08X", uint32(hr)))
	}
}
func setVolume(v int) {
	v = clamp(v)
	if v == volume && !muted {
		return
	}
	volume = v
	muted = false
	save()
	applyVolume()
	redraw()
}
func toggleMute() {
	muted = !muted
	if !muted && volume == 0 {
		volume = 50
	}
	save()
	applyVolume()
	redraw()
}

// Scope the mixer to the browser process and its descendants, not the Windows master volume.
func audioPIDs() map[uint32]bool {
	ids := map[uint32]bool{uint32(os.Getpid()): true}
	for _, v := range []view{browser, player} {
		if v.core != 0 {
			var id uint32
			if !failed(method(v.core, 37, uintptr(unsafe.Pointer(&id)))) && id != 0 {
				ids[id] = true
			}
		}
	}
	type entry struct {
		Size, Usage, PID        uint32
		Heap                    uintptr
		Module, Threads, Parent uint32
		Priority                int32
		Flags                   uint32
		Exe                     [260]uint16
	}
	snap := call(kernel, "CreateToolhelp32Snapshot", 2, 0)
	if snap == ^uintptr(0) {
		return ids
	}
	defer call(kernel, "CloseHandle", snap)
	var e entry
	e.Size = uint32(unsafe.Sizeof(e))
	parents := map[uint32]uint32{}
	for ok := call(kernel, "Process32FirstW", snap, uintptr(unsafe.Pointer(&e))); ok != 0; ok = call(kernel, "Process32NextW", snap, uintptr(unsafe.Pointer(&e))) {
		parents[e.PID] = e.Parent
	}
	for changed := true; changed; {
		changed = false
		for id, parent := range parents {
			if id != 0 && !ids[id] && ids[parent] {
				ids[id] = true
				changed = true
			}
		}
	}
	return ids
}
func applyVolume() {
	if browser.core == 0 {
		return
	}
	ids := audioPIDs()
	cls := guid("BCDE0395-E52F-467C-8E3D-C4579291692E")
	iid := guid("A95664D2-9614-4F35-A746-DE8DB63617E6")
	var en uintptr
	hr := call(ole, "CoCreateInstance", uintptr(unsafe.Pointer(&cls)), 0, 23, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&en)))
	count := 0
	if !failed(hr) && en != 0 {
		var devs uintptr
		if !failed(method(en, 3, 0, 1, uintptr(unsafe.Pointer(&devs)))) && devs != 0 {
			var n uint32
			method(devs, 3, uintptr(unsafe.Pointer(&n)))
			for i := uint32(0); i < n; i++ {
				var dev uintptr
				if failed(method(devs, 4, uintptr(i), uintptr(unsafe.Pointer(&dev)))) || dev == 0 {
					continue
				}
				mi := guid("77AA99A0-1BD6-484F-8BC7-2C654C9A9B6F")
				var manager uintptr
				if !failed(method(dev, 3, uintptr(unsafe.Pointer(&mi)), 23, 0, uintptr(unsafe.Pointer(&manager)))) && manager != 0 {
					var sessions uintptr
					if !failed(method(manager, 5, uintptr(unsafe.Pointer(&sessions)))) && sessions != 0 {
						var num int32
						method(sessions, 3, uintptr(unsafe.Pointer(&num)))
						for j := int32(0); j < num; j++ {
							var session uintptr
							if failed(method(sessions, 4, uintptr(j), uintptr(unsafe.Pointer(&session)))) || session == 0 {
								continue
							}
							s2 := qi(session, "BFB7FF88-7239-4FC9-8FA2-07C950BE9C6D")
							if s2 != 0 {
								var pid uint32
								var st int32
								if !failed(method(s2, 14, uintptr(unsafe.Pointer(&pid)))) && pid != 0 && ids[pid] && !failed(method(s2, 3, uintptr(unsafe.Pointer(&st)))) && st != 2 {
									vol := qi(session, "87CE5498-68D6-44E5-9215-6DA47EF883D8")
									if vol != 0 {
										var old float32
										var was int32
										level := float32(volume) / 100
										mu := muted || volume == 0
										context := syscall.GUID{}
										if failed(method(vol, 4, uintptr(unsafe.Pointer(&old)))) || math.Abs(float64(old-level)) > 0.002 {
											method(vol, 3, uintptr(math.Float32bits(level)), uintptr(unsafe.Pointer(&context)))
										}
										if failed(method(vol, 6, uintptr(unsafe.Pointer(&was)))) || (was != 0) != mu {
											method(vol, 5, b(mu), uintptr(unsafe.Pointer(&context)))
										}
										rel(vol)
										count++
									}
								}
								rel(s2)
							}
							rel(session)
						}
						rel(sessions)
					}
					rel(manager)
				}
				rel(dev)
			}
			rel(devs)
		}
		rel(en)
	}
	s := "Waiting for playback"
	if failed(hr) {
		s = "Windows mixer unavailable"
	} else if count > 0 {
		s = "Audible volume active"
	}
	if s != audioStatus {
		audioStatus = s
		redraw()
	}
}

// Modern native shell. The two WebViews retain their original session and playback state.
func rgb(r, g, b uint32) uintptr { return uintptr(r | (g << 8) | (b << 16)) }

var side int32 = 208

const top int32 = 76
const miniH int32 = 78
const playerVolumeH int32 = 48

var bg = rgb(16, 17, 20)
var bar = rgb(21, 23, 27)
var surface = rgb(29, 32, 37)
var outline = rgb(45, 48, 54)
var hoverColor = rgb(46, 49, 56)
var fg = rgb(244, 244, 246)
var dim = rgb(157, 162, 173)
var orange = rgb(255, 153, 0)
var activeBG = rgb(64, 43, 21)
var ink = rgb(24, 19, 11)
var titleFont, iconFont, valueFont, compactLogoFont, logoSubFont uintptr
var mx, my int32 = -1, -1

func fill(dc uintptr, r rect, c uintptr) {
	if r.R <= r.L || r.B <= r.T {
		return
	}
	brush := call(gdi, "CreateSolidBrush", c)
	call(user, "FillRect", dc, uintptr(unsafe.Pointer(&r)), brush)
	call(gdi, "DeleteObject", brush)
}
func rounded(dc uintptr, r rect, radius int32, c, border uintptr) {
	if r.R <= r.L || r.B <= r.T {
		return
	}
	brush := call(gdi, "CreateSolidBrush", c)
	pen := call(gdi, "CreatePen", 0, 1, border)
	oldB := call(gdi, "SelectObject", dc, brush)
	oldP := call(gdi, "SelectObject", dc, pen)
	call(gdi, "RoundRect", dc, uintptr(r.L), uintptr(r.T), uintptr(r.R), uintptr(r.B), uintptr(radius), uintptr(radius))
	call(gdi, "SelectObject", dc, oldB)
	call(gdi, "SelectObject", dc, oldP)
	call(gdi, "DeleteObject", brush)
	call(gdi, "DeleteObject", pen)
}
func text(dc uintptr, r rect, s string, c, f uintptr, flags uintptr) {
	call(gdi, "SetBkMode", dc, 1)
	call(gdi, "SetTextColor", dc, c)
	old := call(gdi, "SelectObject", dc, f)
	call(user, "DrawTextW", dc, uintptr(unsafe.Pointer(w(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags|0x800)
	call(gdi, "SelectObject", dc, old)
}
func fontForFace(size int32, weight uintptr, face string) uintptr {
	return call(gdi, "CreateFontW", uintptr(-size), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(w(face))))
}
func fontFor(size int32, weight uintptr) uintptr     { return fontForFace(size, weight, "Segoe UI") }
func line(dc uintptr, x, y, x2, y2 int32, c uintptr) { fill(dc, rect{x, y, x2, y2}, c) }
func in(x, y int32, r rect) bool                     { return x >= r.L && x < r.R && y >= r.T && y < r.B }
func hovered(r rect) bool                            { return in(mx, my, r) }

type control struct {
	r                   rect
	label, action, icon string
	active, primary     bool
}

func drawControl(dc uintptr, h control) {
	h.label = tr(h.label)
	col, border, label := surface, outline, fg
	disabled := strings.HasPrefix(h.action, "mini") && !miniPlayback.enabled(h.action)
	if h.active {
		col, border, label = activeBG, activeBG, orange
	}
	if hovered(h.r) {
		col, border = hoverColor, hoverColor
		if h.active {
			col, border = rgb(83, 54, 23), rgb(83, 54, 23)
		}
	}
	if h.primary {
		col, border, label = orange, orange, ink
		if hovered(h.r) {
			col, border = rgb(255, 181, 69), rgb(255, 181, 69)
		}
	}
	if disabled {
		col, border, label = surface, outline, dim
	}
	rounded(dc, h.r, 12, col, border)
	if h.icon != "" && h.label != "" {
		text(dc, rect{h.r.L + 10, h.r.T, h.r.L + 38, h.r.B}, h.icon, label, iconFont, 0x25)
		text(dc, rect{h.r.L + 44, h.r.T, h.r.R - 8, h.r.B}, h.label, label, font, 0x24|0x8000)
	} else if h.icon != "" {
		text(dc, h.r, h.icon, label, iconFont, 0x25)
	} else {
		f := font
		if side < 150 && h.r.R <= side {
			f = smallFont
		}
		text(dc, h.r, h.label, label, f, 0x25|0x8000)
	}
}
func navControls() []control {
	a := []control{
		{rect{12, 110, side - 12, 156}, "Home", "Home", "\uE80F", tab == "Home" && !showPlayer, false},
		{rect{12, 164, side - 12, 210}, "Library", "Library", "\uE8F1", tab == "Library" && !showPlayer, false},
		{rect{12, 246, side - 12, 292}, "Options", "Options", "\uE713", tab == "Options" && !showPlayer, false},
	}
	if side < 200 {
		for i := range a {
			a[i].icon = ""
		}
	}
	a = append(a, control{rect{12, height - 103, side - 12, height - 68}, "About", "about", "", false, false})
	return a
}
func toolbarControls() []control {
	r := width - 18
	a := []control{{rect{r - 126, 18, r - 88, 56}, "", "back", "\uE72B", false, false}, {rect{r - 82, 18, r - 44, 56}, "", "forward", "\uE72A", false, false}, {rect{r - 38, 18, r, 56}, "", "refresh", "\uE72C", false, false}}
	if showPlayer {
		a = append(a, control{rect{r - 350, 18, r - 138, 56}, "Back to Audible", "return", "\uE72B", false, true})
	}
	return a
}
func miniControls() []control {
	if player.core == 0 || showPlayer {
		return nil
	}
	y := height - miniH
	g := miniLayout(side, width)
	label := "Open player"
	if g.Compact {
		label = ""
	}
	a := []control{
		{rect{g.RestoreLeft, y + 18, g.RestoreRight, y + 60}, label, "restore", "\uE8A7", false, true},
		{rect{g.CloseLeft, y + 18, g.CloseRight, y + 60}, "", "closeplayer", "\uE8BB", false, false},
	}
	x := g.TransportLeft
	playIcon := "\uE768"
	if miniPlayback.Known && miniPlayback.Playing {
		playIcon = "\uE769"
	}
	a = append(a,
		control{rect{x, y + 4, x + 42, y + 42}, "", "miniPrevious", "\uE892", false, false},
		control{rect{x + 48, y + 4, x + 90, y + 42}, "−30", "miniBack", "", false, false},
		control{rect{x + 96, y + 1, x + 140, y + 45}, "", "miniToggle", playIcon, false, true},
		control{rect{x + 146, y + 4, x + 188, y + 42}, "+30", "miniForward", "", false, false},
		control{rect{x + 194, y + 4, x + 236, y + 42}, "", "miniNext", "\uE893", false, false},
	)
	return a
}
func sliderRect() rect { return rect{side + 44, 204, width - 120, 230} }

func compactVolumeGeometry() volumeGeometry {
	return miniVolumeLayout(side, width, height-miniH)
}
func fullVolumeGeometry() volumeGeometry {
	return fullVolumeLayout(side, width, height-playerVolumeH)
}
func volumeSlider(g volumeGeometry) rect {
	return rect{g.TrackLeft, g.Top, g.TrackRight + 1, g.Bottom}
}
func volumeMuteButton(g volumeGeometry) control {
	icon := "\uE767"
	if muted || volume == 0 {
		icon = "\uE74F"
	}
	return control{rect{g.MuteLeft, g.Top, g.MuteRight, g.Bottom}, "", "mute", icon, muted || volume == 0, false}
}
func drawVolumeSlider(dc uintptr, sr rect) {
	cy := (sr.T + sr.B) / 2
	limit := sr.R - 1
	pos := sr.L + int32(volume)*(limit-sr.L)/100
	color := orange
	if muted {
		color = dim
	}
	rounded(dc, rect{sr.L, cy - 3, limit, cy + 3}, 6, outline, outline)
	if pos > sr.L {
		rounded(dc, rect{sr.L, cy - 3, pos, cy + 3}, 6, color, color)
	}
	rounded(dc, rect{pos - 6, cy - 6, pos + 6, cy + 6}, 12, color, color)
}
func drawVolumeStrip(dc uintptr, g volumeGeometry) {
	drawControl(dc, volumeMuteButton(g))
	drawVolumeSlider(dc, volumeSlider(g))
	text(dc, rect{g.ValueLeft, g.Top, g.ValueRight, g.Bottom}, fmt.Sprintf("%d%%", volume), orange, smallFont, 0x25)
}
func visibleSliders() []rect {
	var result []rect
	if showPlayer && player.core != 0 {
		result = append(result, volumeSlider(fullVolumeGeometry()))
	} else if tab == "Options" {
		result = append(result, sliderRect())
	}
	if player.core != 0 && !showPlayer {
		result = append(result, volumeSlider(compactVolumeGeometry()))
	}
	return result
}
func optionControls() []control {
	x := side + 44
	w := width - side - 48
	mid := side + 24 + w/2
	a := []control{
		{rect{x, 237, x + 44, 267}, "−", "vol-", "", false, false},
		{rect{x + 52, 237, x + 96, 267}, "+", "vol+", "", false, false},
		{rect{x + 106, 237, x + 236, 267}, muteLabel(), "mute", "", muted || volume == 0, false},
		{rect{x, 321, mid - 22, 351}, "Last tab", "startLast", "", startup == "LastTab", false},
		{rect{x, 357, mid - 22, 387}, "Library", "startLibrary", "", startup == "Library", false},
		{rect{x, 393, mid - 22, 423}, "Home", "startHome", "", startup == "Home", false},
		{rect{mid + 22, 321, width - 44, 351}, "Dark theme", "dark", "", dark, false},
		{rect{mid + 22, 357, width - 44, 387}, "Light theme", "light", "", !dark, false},
	}
	// Six native language names stay readable without knowing the current language.
	colWidth := (width - 44 - x - 16) / 3
	for i, l := range languages {
		left := x + int32(i%3)*(colWidth+8)
		y := int32(471 + (i/3)*35)
		a = append(a, control{rect{left, y, left + colWidth, y + 29}, l.name, "lang:" + l.code, "", language == l.code, false})
	}
	return a
}
func muteLabel() string {
	if muted || volume == 0 {
		return "Muted"
	}
	return "Mute"
}
func displayMiniTitle() string {
	if miniTitle == "Audible player" {
		return tr(miniTitle)
	}
	return miniTitle
}
func pageTitle() string {
	if showPlayer {
		return "Player"
	}
	switch tab {
	case "Library":
		return "Library"
	case "Options":
		return "Options"
	}
	return "Home"
}
func paintUI(dc uintptr) {
	fill(dc, rect{0, 0, width, height}, bg)
	fill(dc, rect{0, 0, side, height}, bar)
	line(dc, side-1, 0, side, height, outline)
	// A simple two-line wordmark, centered even in compact mode.
	logo := largeFont
	if side < 150 {
		logo = compactLogoFont
	}
	text(dc, rect{8, 9, side - 8, 50}, "Audible", orange, logo, 0x25)
	text(dc, rect{8, 48, side - 8, 69}, "Desktop", fg, logoSubFont, 0x25)
	labelX := int32(24)
	if side < 150 {
		labelX = 10
	}
	text(dc, rect{labelX, 78, side - 8, 101}, tr("NAVIGATION"), dim, smallFont, 0x24)
	text(dc, rect{labelX, 218, side - 8, 240}, tr("PREFERENCES"), dim, smallFont, 0x24|0x8000)
	for _, h := range navControls() {
		drawControl(dc, h)
		if h.active {
			rounded(dc, rect{12, h.r.T + 10, 16, h.r.B - 10}, 4, orange, orange)
		}
	}
	if player.core != 0 {
		y := int32(318)
		rounded(dc, rect{12, y, side - 12, y + 64}, 14, surface, outline)
		caption := "Integrated player"
		if side < 150 {
			caption = "Player"
		}
		text(dc, rect{15, y + 4, side - 15, y + 32}, tr(caption), fg, font, 0x25|0x8000)
		s := "Minimized"
		if showPlayer {
			s = "Open"
		}
		text(dc, rect{15, y + 33, side - 15, y + 58}, tr(s), orange, smallFont, 0x25)
	}
	text(dc, rect{labelX, height - 61, side - 8, height - 36}, "Version "+appVersion, dim, smallFont, 0x24|0x8000)
	footer := "Unofficial app"
	if side < 150 {
		footer = "Unofficial"
	}
	text(dc, rect{labelX, height - 36, side - 8, height - 12}, tr(footer), dim, smallFont, 0x24|0x8000)
	fill(dc, rect{side, 0, width, top}, bg)
	titleRight := width - 160
	if showPlayer {
		titleRight = width - 380
	}
	text(dc, rect{side + 22, 8, titleRight, 46}, tr(pageTitle()), fg, titleFont, 0x24|0x8000)
	subtitle := "Audible Canada"
	if tab == "Options" && !showPlayer {
		subtitle = "Customize your experience"
	}
	if showPlayer {
		subtitle = "Your audiobook"
	}
	text(dc, rect{side + 23, 43, titleRight, 65}, tr(subtitle), dim, smallFont, 0x24|0x8000)
	for _, h := range toolbarControls() {
		drawControl(dc, h)
	}
	line(dc, side+18, top-1, width-18, top, outline)
	if !showPlayer && tab == "Options" {
		x := side + 24
		r := width - 24
		mid := x + (r-x)/2
		text(dc, rect{x, 82, r, 113}, tr("Your preferences"), fg, largeFont, 0x24)
		text(dc, rect{x, 113, r, 136}, tr("Settings are saved automatically."), dim, smallFont, 0x24)
		rounded(dc, rect{x, 142, r, 278}, 16, surface, outline)
		text(dc, rect{x + 20, 148, r - 100, 175}, tr("Application volume"), fg, titleFont, 0x24)
		text(dc, rect{x + 20, 175, r - 90, 201}, tr("Independent of Windows master volume."), dim, smallFont, 0x24)
		text(dc, rect{r - 108, 152, r - 20, 198}, fmt.Sprintf("%d %%", volume), orange, valueFont, 0x26)
		drawVolumeSlider(dc, sliderRect())
		text(dc, rect{x + 266, 237, r - 16, 267}, tr(audioStatus), dim, smallFont, 0x26|0x8000)
		rounded(dc, rect{x, 288, mid - 8, 435}, 16, surface, outline)
		rounded(dc, rect{mid + 8, 288, r, 435}, 16, surface, outline)
		text(dc, rect{x + 20, 292, mid - 18, 319}, tr("On startup"), fg, titleFont, 0x24)
		text(dc, rect{mid + 22, 292, r - 18, 319}, tr("Website appearance"), fg, titleFont, 0x24)
		text(dc, rect{mid + 22, 393, r - 20, 423}, tr("App shell stays dark"), dim, smallFont, 0x24|0x8000)
		rounded(dc, rect{x, 445, r, 565}, 16, surface, outline)
		text(dc, rect{x + 20, 446, r - 20, 469}, tr("Interface language"), fg, titleFont, 0x24)
		text(dc, rect{x + 20, 537, r - 20, 561}, tr("Website language depends on Audible."), dim, smallFont, 0x24|0x8000)
		for _, h := range optionControls() {
			drawControl(dc, h)
		}
	} else if !ready {
		r := rect{side + 24, 100, width - 24, 230}
		rounded(dc, r, 18, surface, outline)
		text(dc, rect{r.L + 24, r.T + 12, r.R - 24, r.T + 60}, "Audible", orange, titleFont, 0x24)
		text(dc, rect{r.L + 24, r.T + 60, r.R - 24, r.B - 14}, tr(status), fg, font, 0x10)
	}
	if player.core != 0 && showPlayer {
		y := height - playerVolumeH
		fill(dc, rect{side, y, width, height}, bar)
		line(dc, side, y, width, y+1, outline)
		drawVolumeStrip(dc, fullVolumeGeometry())
	}
	if player.core != 0 && !showPlayer {
		y := height - miniH
		fill(dc, rect{side, y, width, height}, bar)
		line(dc, side, y, width, y+1, outline)
		rounded(dc, rect{side + 18, y + 13, side + 70, y + 65}, 14, activeBG, activeBG)
		text(dc, rect{side + 18, y + 13, side + 70, y + 65}, "\uE8D6", orange, iconFont, 0x25)
		g := miniLayout(side, width)
		text(dc, rect{side + 82, y + 7, g.TitleRight, y + 42}, displayMiniTitle(), fg, font, 0x24|0x8000)
		caption := "Player minimized"
		if miniFailure || !miniPlayback.Toggle {
			caption = "Open player for controls"
		}
		text(dc, rect{side + 82, y + 40, g.TitleRight, y + 65}, tr(caption), dim, smallFont, 0x24|0x8000)
		for _, h := range miniControls() {
			drawControl(dc, h)
		}
		drawVolumeStrip(dc, compactVolumeGeometry())
	}
}
func showPaint() {
	var ps paint
	dc := call(user, "BeginPaint", hwnd, uintptr(unsafe.Pointer(&ps)))
	defer call(user, "EndPaint", hwnd, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 || width <= 0 || height <= 0 {
		return
	}
	mem := call(gdi, "CreateCompatibleDC", dc)
	bmp := call(gdi, "CreateCompatibleBitmap", dc, uintptr(width), uintptr(height))
	if mem == 0 || bmp == 0 {
		if bmp != 0 {
			call(gdi, "DeleteObject", bmp)
		}
		if mem != 0 {
			call(gdi, "DeleteDC", mem)
		}
		paintUI(dc)
		return
	}
	old := call(gdi, "SelectObject", mem, bmp)
	paintUI(mem)
	call(gdi, "BitBlt", dc, 0, 0, uintptr(width), uintptr(height), mem, 0, 0, 0x00CC0020)
	call(gdi, "SelectObject", mem, old)
	call(gdi, "DeleteObject", bmp)
	call(gdi, "DeleteDC", mem)
}

var dragSlider rect

func slider(x int32) {
	setVolume(volumeAt(x, dragSlider.L, dragSlider.R-1))
}
func controls() []control {
	a := append(navControls(), toolbarControls()...)
	a = append(a, miniControls()...)
	if player.core != 0 {
		if showPlayer {
			a = append(a, volumeMuteButton(fullVolumeGeometry()))
		} else {
			a = append(a, volumeMuteButton(compactVolumeGeometry()))
		}
	}
	if tab == "Options" && !showPlayer {
		a = append(a, optionControls()...)
	}
	return a
}
func hoverAt(x, y int32) string {
	for _, h := range controls() {
		if in(x, y, h.r) {
			return h.action
		}
	}
	return ""
}
func onClick(x, y int32) {
	for _, r := range visibleSliders() {
		if in(x, y, r) {
			dragSlider = r
			dragging = true
			call(user, "SetCapture", hwnd)
			slider(x)
			return
		}
	}
	for _, h := range controls() {
		if !in(x, y, h.r) {
			continue
		}
		if strings.HasPrefix(h.action, "lang:") {
			code := strings.TrimPrefix(h.action, "lang:")
			if validLanguage(code) && code != language {
				oldHome := home
				language = code
				home, library = storefront(language)
				save()
				if oldHome != home && browser.core != 0 {
					target := home
					if browserTab == "Library" {
						target = library
					}
					navigate(browser, target)
				}
				redraw()
			}
			return
		}
		switch h.action {
		case "about":
			showAbout()
		case "Home", "Library", "Options":
			selectTab(h.action)
		case "back":
			if !showPlayer && tab != "Options" {
				method(browser.core, 40)
			}
		case "forward":
			if !showPlayer && tab != "Options" {
				method(browser.core, 41)
			}
		case "refresh":
			if showPlayer {
				method(player.core, 31)
			} else if tab != "Options" {
				if browser.core != 0 {
					method(browser.core, 31)
				}
			}
		case "return":
			showPlayer = false
			layout()
			updateMini("")
		case "miniPrevious", "miniBack", "miniToggle", "miniForward", "miniNext":
			if miniPlayback.enabled(h.action) {
				updateMini(h.action)
			}
		case "restore":
			showPlayer = true
			layout()
		case "closeplayer":
			closeView(&player)
			resetMini()
			showPlayer = false
			layout()
		case "vol-":
			setVolume(volume - 5)
		case "vol+":
			setVolume(volume + 5)
		case "mute":
			toggleMute()
		case "startLast":
			startup = "LastTab"
			save()
			redraw()
		case "startLibrary":
			startup = "Library"
			save()
			redraw()
		case "startHome":
			startup = "Home"
			save()
			redraw()
		case "dark":
			dark = true
			save()
			theme(browser)
			theme(player)
			redraw()
		case "light":
			dark = false
			save()
			theme(browser)
			theme(player)
			redraw()
		}
		return
	}
}

func windowProc(h uintptr, m uint32, a, z uintptr) uintptr {
	switch m {
	case 0x0005:
		layout()
		return 0
	case 0x000F:
		showPaint()
		return 0
	case 0x0014:
		return 1
	case 0x0201:
		call(user, "SetFocus", h)
		onClick(int32(int16(z)), int32(int16(z>>16)))
		return 0
	case 0x0200:
		x, y := int32(int16(z)), int32(int16(z>>16))
		if dragging {
			slider(x)
		}
		old := hoverAt(mx, my)
		mx, my = x, y
		if old != hoverAt(mx, my) {
			redraw()
		}
		type track struct {
			Size, Flags uint32
			H           uintptr
			Hover       uint32
		}
		t := track{uint32(unsafe.Sizeof(track{})), 2, h, 0}
		call(user, "TrackMouseEvent", uintptr(unsafe.Pointer(&t)))
		return 0
	case 0x02A3:
		mx, my = -1, -1
		redraw()
		return 0
	case 0x0202:
		if dragging {
			dragging = false
			call(user, "ReleaseCapture")
		}
		return 0
	case 0x0215:
		dragging = false
		return 0
	case 0x0113:
		if !closing {
			ticks++
			applyVolume()
			if player.core != 0 {
				// Poll the full player too, to restore its glyph in dark mode.
				updateMini("")
			}
			if player.core != 0 && !showPlayer {
				title := stringOut(player.core, 48)
				if title == "" {
					title = "Audible player"
				}
				if title != miniTitle {
					miniTitle = title
					redraw()
				}
			}
		}
		return 0
	case 0x0024:
		if z != 0 {
			r := (*[5]point)(unsafe.Pointer(z))
			r[3] = point{780, 690}
		}
		return 0
	case 0x8001:
		if player.core != 0 {
			closeView(&player)
			resetMini()
			showPlayer = false
			layout()
		}
		return 0
	case 0x0010:
		closing = true
		save()
		call(user, "KillTimer", h, 1)
		closeView(&player)
		closeView(&browser)
		rel(env)
		call(user, "DestroyWindow", h)
		return 0
	case 0x0002:
		call(user, "PostQuitMessage", 0)
		return 0
	}
	return call(user, "DefWindowProcW", h, uintptr(m), a, z)
}
func main() {
	runtime.LockOSThread()
	// Keep runtime data in the current user's application data directory.
	// An explicit environment override is available for advanced users.
	var err error
	root, err = profileRoot(os.Getenv("LOCALAPPDATA"), os.Getenv("AUDIBLE_DESKTOP_HOME"))
	if err != nil {
		alert(tr(err.Error()))
		return
	}
	data = filepath.Join(root, "data")
	if e := os.MkdirAll(data, 0700); e != nil {
		alert(tr("Could not open data directory: ") + data + "\n" + e.Error())
		return
	}
	// A shared browser profile must not be opened by two copies simultaneously.
	mutex, _, mutexErr := kernel.NewProc("CreateMutexW").Call(0, 1, uintptr(unsafe.Pointer(w(`Local\AudibleDesktop_Portable_Profile`))))
	if mutex != 0 {
		if mutexErr == syscall.Errno(183) {
			call(kernel, "CloseHandle", mutex)
			alert(tr("Audible Desktop is already open."))
			return
		}
		defer call(kernel, "CloseHandle", mutex)
	}
	log("Audible Desktop portable " + appVersion + " — startup")
	readPrefs()
	tab = last
	if startup != "LastTab" {
		tab = startup
	}
	if tab == "Library" {
		browserTab = "Library"
	}
	call(ole, "CoInitializeEx", 0, 2)
	defer call(ole, "CoUninitialize")
	initHandlers()
	font = fontFor(16, 500)
	largeFont = fontFor(30, 650)
	compactLogoFont = fontFor(24, 650)
	logoSubFont = fontFor(13, 500)
	smallFont = fontFor(13, 400)
	titleFont = fontFor(22, 600)
	valueFont = fontFor(29, 650)
	iconFont = fontForFace(19, 400, "Segoe MDL2 Assets")
	instance := call(kernel, "GetModuleHandleW", 0)
	icon := call(user, "LoadIconW", instance, 101)
	if icon == 0 {
		icon = call(user, "LoadIconW", 0, 32512)
	}
	class := w("AudibleNativePortable")
	c := wc{Size: uint32(unsafe.Sizeof(wc{})), Style: 3, Proc: syscall.NewCallback(windowProc), Instance: instance, Icon: icon, Cursor: call(user, "LoadCursorW", 0, 32512), Class: class, SmallIcon: icon}
	if call(user, "RegisterClassExW", uintptr(unsafe.Pointer(&c))) == 0 {
		alert(tr("Could not create Windows window."))
		return
	}
	hwnd = call(user, "CreateWindowExW", 0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(w("Audible Desktop"))), 0x02CF0000, 0x80000000, 0x80000000, 1250, 820, 0, 0, instance, 0)
	if hwnd == 0 {
		alert(tr("Could not create Windows window."))
		return
	}
	one := int32(1)
	dwm := syscall.NewLazyDLL("dwmapi.dll")
	if f := dwm.NewProc("DwmSetWindowAttribute"); f.Find() == nil {
		f.Call(hwnd, 20, uintptr(unsafe.Pointer(&one)), 4)
	}
	call(user, "ShowWindow", hwnd, 5)
	layout()
	call(user, "UpdateWindow", hwnd)
	call(user, "SetTimer", hwnd, 1, 1000, 0)
	startWeb()
	var msg message
	for {
		r := int32(call(user, "GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0))
		if r <= 0 {
			break
		}
		call(user, "TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		call(user, "DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
	for _, f := range []uintptr{font, largeFont, smallFont, titleFont, valueFont, iconFont, compactLogoFont, logoSubFont} {
		call(gdi, "DeleteObject", f)
	}
}
