package buildinfo

import (
	"runtime"
	"strings"
)

// Variáveis injetáveis em tempo de compilação via -ldflags:
//
//	-X app/support/buildinfo.Version=2.1.0
//	-X app/support/buildinfo.Commit=<git-sha>
//	-X app/support/buildinfo.BuiltAt=<utc-iso8601>
var (
	Version = "2.1.1"
	Commit  = "dev"
	BuiltAt = ""
)

type Info struct {
	Versao    string `json:"versao"`
	Commit    string `json:"commit"`
	BuiltAt   string `json:"built_at,omitempty"`
	GoVersion string `json:"go_version"`
}

func Current() Info {
	v := strings.TrimSpace(Version)
	if v == "" {
		v = "2.1.1"
	}
	c := strings.TrimSpace(Commit)
	if c == "" {
		c = "dev"
	}
	return Info{
		Versao:    v,
		Commit:    c,
		BuiltAt:   strings.TrimSpace(BuiltAt),
		GoVersion: runtime.Version(),
	}
}
