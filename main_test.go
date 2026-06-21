package main

import (
	"testing"

	"github.com/gost-dom/browser"
	"github.com/gost-dom/browser/html"
	"github.com/gost-dom/browser/scripting/v8engine"
	"github.com/gost-dom/browser/testing/gosttest"
	"github.com/stretchr/testify/assert"
)

func TestWebBrowser(t *testing.T) {
	t.Parallel()
	b := browser.New(
		browser.WithScriptEngine(v8engine.DefaultEngine()),
		// Alternatively (adjust imports accordingly), using Sobek, a pure Go
		// JavaScript engine:
		// browser.WithScriptEngine(sobekengine.DefaultEngine()),
		browser.WithHandler(getRootHandler()),
		browser.WithLogger(gosttest.NewTestingLogger(t)),
		browser.WithContext(t.Context()),
	)
	win, err := b.Open("http://example.com/") // Host is ignored
	assert.NoError(t, err)
	win.Document().GetElementById("test-button").(html.HTMLElement).Click()

	resultField := win.Document().GetElementById("output-element")
	assert.Equal(t, "The button was clicked", resultField.TextContent())
}
