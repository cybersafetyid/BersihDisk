package uninstall

import (
	"context"
	"debug/buildinfo"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// goBins lists the programs `go install` put in GOPATH/bin. Removing one is
// deleting its file, so the recipe has no command.
type goBins struct{}

func (goBins) ID() string { return "go" }

func (goBins) List(ctx context.Context, h Host) ([]Installed, error) {
	dir, custom := goBinDir(ctx, h)
	if dir == "" {
		return nil, ErrUnavailable
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, ErrUnavailable
	}
	var pkgs []Installed
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		path := filepath.Join(dir, e.Name())
		// A custom GOBIN may be a shared folder such as ~/.local/bin.
		if custom {
			if _, err := buildinfo.ReadFile(path); err != nil {
				continue
			}
		}
		pkgs = append(pkgs, Installed{
			ID: "go:" + e.Name(), Provider: "go", Kind: KindPackage,
			Name: strings.TrimSuffix(e.Name(), ".exe"), Path: path, Icon: "go",
			recipe: Recipe{Paths: []Residue{{Spec: path, Exact: true}}},
		})
	}
	return pkgs, nil
}

// goBinDir is where `go install` puts programs on this machine. `go env` also
// sees settings written by `go env -w`, which the environment does not. custom
// reports a GOBIN that is not the bin folder of GOPATH.
func goBinDir(ctx context.Context, h Host) (dir string, custom bool) {
	var env struct{ GOBIN, GOPATH string }
	if tool, err := h.Run.Look("go"); err == nil {
		if out, err := h.Run.Run(ctx, tool, "env", "-json", "GOBIN", "GOPATH"); err == nil {
			_ = json.Unmarshal(out, &env)
		}
	}
	if env.GOBIN == "" {
		env.GOBIN = os.Getenv("GOBIN")
	}
	gopathBin := ""
	if list := filepath.SplitList(env.GOPATH); len(list) > 0 {
		gopathBin = filepath.Join(list[0], "bin")
	} else if h.Home != "" {
		gopathBin = filepath.Join(h.Home, "go", "bin")
	}
	if env.GOBIN == "" || filepath.Clean(env.GOBIN) == gopathBin {
		return gopathBin, false
	}
	return filepath.Clean(env.GOBIN), true
}
