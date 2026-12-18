package manager

import (
	"context"
	"fmt"
	"strings"

	"github.com/lucidfrontier45/i/internal/types"
	"golang.org/x/mod/semver"
)

const minGrdIncludeVersion = "0.16.0"

type grdDriver struct{}

func init() {
	Register(&grdDriver{})
}

func (g *grdDriver) Name() string {
	return "grd"
}

// run executes grd and wraps a failure with the action label, trimming the
// captured output (grd pads its output with blank lines).
func (g *grdDriver) run(ctx context.Context, action string, args ...string) error {
	out, err := cmdOutput(ctx, "grd", args...)
	if err != nil {
		return fmt.Errorf("grd %s: %w\n%s", action, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (g *grdDriver) Install(ctx context.Context, spec types.PackageSpec) error {
	if err := g.checkIncludeSupport(ctx, spec.Options); err != nil {
		return err
	}
	args := []string{string(spec.Name), "-y"}
	if spec.Version != "" {
		args = append(args, "--tag", spec.Version)
	}
	g.appendCommonFlags(&args, spec.Options)
	if forceOption(spec.Options) {
		args = append(args, "--force")
	}
	return g.run(ctx, "install", args...)
}

func (g *grdDriver) Upgrade(ctx context.Context, spec types.PackageSpec) error {
	if err := g.checkIncludeSupport(ctx, spec.Options); err != nil {
		return err
	}
	// -y is required: grd's prompt branches refuse to run when stdin
	// is not a TTY, which is always the case under `i`.
	args := []string{string(spec.Name), "-y"}
	g.appendCommonFlags(&args, spec.Options)
	if forceOption(spec.Options) {
		args = append(args, "--force")
	}
	return g.run(ctx, "upgrade", args...)
}

func (g *grdDriver) Remove(ctx context.Context, spec types.PackageSpec) error {
	// grd remove does not accept --destination (or --bin-name); removing a
	// package is keyed solely by its source repo name. Persisted options from
	// `i add --destination ...` must therefore not be forwarded here —
	// upstream grd would error with `unknown flag`. See issue #18.
	return g.run(ctx, "remove", "remove", string(spec.Name))
}

func (g *grdDriver) InstalledVersion(ctx context.Context, spec types.PackageSpec) (string, error) {
	out, err := cmdOutput(ctx, "grd", "info", string(spec.Name))
	if err != nil {
		return "", fmt.Errorf("grd info %s: %w", spec.Name, err)
	}
	return parseGrdInfo(string(out)), nil
}

// checkIncludeSupport verifies the installed grd is new enough to understand
// --include, which was introduced in grd 0.16.0.
func (g *grdDriver) checkIncludeSupport(ctx context.Context, opts map[string]any) error {
	include, ok := opts["include"].(string)
	if !ok || include == "" {
		return nil
	}
	out, err := cmdOutput(ctx, "grd", "--version")
	if err != nil {
		return fmt.Errorf("grd --version: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	version := parseGrdVersion(string(out))
	if version == "" {
		return fmt.Errorf("unexpected grd --version output: %q", strings.TrimSpace(string(out)))
	}
	if !semver.IsValid(normalizeSemver(version)) {
		return fmt.Errorf("cannot parse grd version %q", version)
	}
	if semver.Compare(normalizeSemver(version), normalizeSemver(minGrdIncludeVersion)) < 0 {
		return fmt.Errorf(
			"grd >= %s required for --include (found %s); run 'i get-grd --latest' to upgrade",
			minGrdIncludeVersion,
			version,
		)
	}
	return nil
}

// parseGrdVersion extracts the version token from `grd --version` output.
func parseGrdVersion(output string) string {
	fields := strings.Fields(output)
	if len(fields) == 0 {
		return ""
	}
	return fields[len(fields)-1]
}

// normalizeSemver ensures a leading "v", as required by semver.
func normalizeSemver(v string) string {
	if !strings.HasPrefix(v, "v") {
		return "v" + v
	}
	return v
}

// appendCommonFlags adds destination, bin-name, rename, include, and exclude
// from options when they are present and non-empty.
func (g *grdDriver) appendCommonFlags(args *[]string, opts map[string]any) {
	if dst, ok := opts["destination"].(string); ok && dst != "" {
		*args = append(*args, "--destination", dst)
	}
	if name, ok := opts["bin-name"].(string); ok && name != "" {
		*args = append(*args, "--bin-name", name)
	}
	if rename, ok := opts["rename"].(string); ok && rename != "" {
		*args = append(*args, "--rename", rename)
	}
	if incl, ok := opts["include"].(string); ok && incl != "" {
		*args = append(*args, "--include", incl)
	}
	if excl, ok := opts["exclude"].(string); ok && excl != "" {
		*args = append(*args, "--exclude", excl)
	}
}

// parseGrdInfo extracts the tag from `grd info <pkg>` output.
// Output format: repo=owner/repo;tag=v1.0.0;asset=...;destination=...;binary=...;binary_exists=true
func parseGrdInfo(output string) string {
	for _, field := range strings.Split(strings.TrimSpace(output), ";") {
		kv := strings.SplitN(field, "=", 2)
		if len(kv) == 2 && kv[0] == "tag" {
			return kv[1]
		}
	}
	return ""
}
