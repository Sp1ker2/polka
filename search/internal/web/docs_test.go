package web

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Documentation that lies is worse than none: every case of library.Ask is described, and nothing else is.
func TestEveryAddressIsDescribed(t *testing.T) {
	code, err := os.ReadFile("../library/library.go")
	if err != nil {
		t.Fatal(err)
	}
	_, ask, _ := strings.Cut(string(code), ") Ask(")
	ask, _, _ = strings.Cut(ask, "\n}\n")
	served := map[string]bool{}
	for _, c := range regexp.MustCompile(`(?m)^\tcase (.+):$`).FindAllStringSubmatch(ask, -1) {
		if m := regexp.MustCompile(`^path == "(\w+)"$`).FindStringSubmatch(c[1]); m != nil {
			served["/api/"+m[1]] = true
			continue
		}
		m := regexp.MustCompile(`^len\(parts\) == (\d)`).FindStringSubmatch(c[1])
		if m == nil {
			t.Fatalf("a case of a new kind, teach this test to read it: %s", c[1])
		}
		n, _ := strconv.Atoi(m[1])
		parts := strings.Split(strings.Repeat("{} ", n-1)+"{}", " ")
		for _, p := range regexp.MustCompile(`parts\[(\d)\] == "(\w+)"`).FindAllStringSubmatch(c[1], -1) {
			i, _ := strconv.Atoi(p[1])
			parts[i] = p[2]
		}
		served["/api/"+strings.Join(parts, "/")] = true
	}
	b, err := os.ReadFile("../../../web/public/docs/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]any
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	for path, all := range doc.Paths {
		name := regexp.MustCompile(`\{\w+\}`).ReplaceAllString(path, "{}")
		if !served[name] || len(all) != 1 || all["get"] == nil {
			t.Errorf("%s is described but not served", path)
		}
		delete(served, name)
	}
	for name := range served {
		t.Errorf("%s is served but not described", name)
	}
}
