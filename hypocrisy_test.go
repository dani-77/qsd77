package main

import (
	"slices"
	"strings"
	"testing"
)

func TestHypocrisyCommand(t *testing.T) {
	for call, want := range map[string]string{
		"launcher toggle":          "hypocrisy launcher toggle",
		"lockscreen lock":          "amorphis --backend x11",
		"osd volumeUp":             "hypocrisy volume up",
		"osd volumeMuteToggle":     "hypocrisy volume mute",
		"osd brightnessDown":       "hypocrisy brightness down",
		"musicpicker toggle":       "hypocrisy music toggle",
		"volume up":                "hypocrisy volume up",
		"wallpaper set /tmp/a.png": "hypocrisy wallpaper set /tmp/a.png",
	} {
		got, err := hypocrisyCommand(strings.Fields(call))
		if err != nil || !slices.Equal(got, strings.Fields(want)) {
			t.Errorf("%s: got %v, %v; want %s", call, got, err, want)
		}
	}
	if _, err := hypocrisyCommand([]string{"ollamachat", "toggle"}); err == nil {
		t.Error("ollamachat: no error")
	}
}
