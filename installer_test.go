package main

import (
	"bytes"
	"os"
	"testing"
)

func TestInstalledExtensionID(t *testing.T) {
	template, err := os.ReadFile("boxutils-helper.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"gagpkhipmdbjnflmcfjjchoielldogmm", "abcdefghijklmnopabcdefghijklmnop"} {
		data := bytes.ReplaceAll(template, []byte("__EXTENSION_ID__"), []byte(id))
		got, err := installedExtensionID(data)
		if err != nil || got != id {
			t.Fatalf("ID not preserved: %v", err)
		}
	}
	for _, origin := range []string{
		"chrome-extension://abcdefghijklmnop/",
		"chrome-extension://abcdefghijklmnopabcdefghijklmnox/",
		"chrome-extension://Abcdefghijklmnopabcdefghijklmnop/",
		"https://abcdefghijklmnopabcdefghijklmnop/",
		"chrome-extension://abcdefghijklmnopabcdefghijklmnop/extra",
		`chrome-extension://abcdefghijklmnopabcdefghijklmnop/","chrome-extension://gagpkhipmdbjnflmcfjjchoielldogmm/`,
	} {
		data := bytes.ReplaceAll(template, []byte("chrome-extension://__EXTENSION_ID__/"), []byte(origin))
		if _, err := installedExtensionID(data); err == nil {
			t.Fatal("accepted invalid or ambiguous origin")
		}
	}
	for _, data := range []string{"", "{", "{}", `{"name":"other","allowed_origins":["chrome-extension://abcdefghijklmnopabcdefghijklmnop/"]}`} {
		if _, err := installedExtensionID([]byte(data)); err == nil {
			t.Fatal("accepted invalid manifest")
		}
	}
}
