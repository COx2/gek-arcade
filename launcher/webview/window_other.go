//go:build !windows

package main

// arcade pack --webview makes only the one for Windows. This is enough to compile and test the rest on other systems.

type fullscreen struct{ window uintptr }

func (f *fullscreen) set(bool) {}

func windowSize(uintptr) (width, height int) { return pageWidth, pageHeight }

func report(string, error) {}
