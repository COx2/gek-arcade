//go:build !windows && !darwin

package main

import "github.com/crgimenes/glaze"

// arcade pack --webview is for Windows and macOS. This is enough to compile and test the rest on other systems.

const startHint = ""

type fullscreen struct{ window uintptr }

func (f *fullscreen) set(bool) {}

func windowSize(uintptr) (width, height int) { return pageWidth, pageHeight }

func addMenu(string, glaze.WebView) error { return nil }

func report(string, error) {}
