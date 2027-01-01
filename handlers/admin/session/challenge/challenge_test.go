package challenge

import "testing"

func TestOnlyAdminPathsAreOpenedAfterTheLogin(t *testing.T) {
	for target, want := range map[string]bool{
		"/admin/vendors":            true,
		"/admin/vendors?page=2":     true,
		"/admin/users/5#notes":      true,
		"":                          false,
		"/admin":                    false,
		"/administrator":            false,
		"//evil.example/admin/":     false,
		"/admin//evil.example":      false,
		"/admin/\\evil.example":     false,
		"/admin/x\r\nSet-Cookie":    false,
		"https://evil.example":      false,
		"http://example.com/admin/": false,
		"/profile":                  false,
	} {
		if got := isAdminPath(target); got != want {
			t.Errorf("isAdminPath(%q) = %v, want %v", target, got, want)
		}
	}
}
