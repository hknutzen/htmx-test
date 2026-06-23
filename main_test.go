package main

import (
	"testing"

	"github.com/gost-dom/browser"
	"github.com/gost-dom/browser/scripting/sobekengine"
	"github.com/gost-dom/browser/testing/gosttest"
	"github.com/stretchr/testify/assert"
)

func TestWebBrowser(t *testing.T) {
	t.Parallel()
	b := browser.New(
		browser.WithScriptEngine(sobekengine.DefaultEngine()),
		browser.WithHandler(getRootHandler()),
		browser.WithLogger(gosttest.NewTestingLogger(t)),
		browser.WithContext(t.Context()),
	)
	_, err := b.Open("http://example.com/") // Host is ignored
	assert.NoError(t, err)
	/*
		tab, err := win.Document().QuerySelector(`#services a[hx-get="/services/user"]`)
		assert.NoError(t, err)
		tab.(html.HTMLElement).Click()

		row1, err := win.Document().QuerySelector(`#services a[hx-get^="/details/"]`)
		assert.NoError(t, err)
		assert.Equal(t, "Genutzter-Service-1", row1.TextContent())
	*/
}
