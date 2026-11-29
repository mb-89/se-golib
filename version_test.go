// se:template se/software-go-library 1.0.0

package segolib_test

import (
	"os"
	"regexp"
	"testing"

	"se-golib"
)

// The library's Version is the one release.toml names, which the release cuts as its tag.
func TestVersionIsTheOneReleaseTomlNames(t *testing.T) {
	text, err := os.ReadFile("release.toml")
	if err != nil {
		t.Fatal(err)
	}
	found := regexp.MustCompile(`(?m)^version = "([^"]+)"$`).FindSubmatch(text)
	if found == nil {
		t.Fatal(`release.toml names no version = "<major>.<minor>.<patch>"`)
	}
	if string(found[1]) != segolib.Version {
		t.Fatalf("Version is %s, release.toml names %s", segolib.Version, found[1])
	}
}
