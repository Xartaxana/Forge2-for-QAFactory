// card: C4-14

// Package install verifies and installs a released factory package.
package install

import (
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"factory/tools/local"
	"factory/tools/paths"
)

// Usage is the command's form, read by cmd's table and every shape refusal.
const Usage = "install --digest | --project <folder> --trust-sha256 <approved digest> [--after-cut]"

// CheckArgs refuses a mistyped argument list with no store, stdin or file.
func CheckArgs(args []string) error {
	_, err := parse(args)
	return err
}

const (
	marker   = paths.Marker
	current  = "factory"
	previous = "factory.previous"
	incoming = "factory.incoming"
	staged   = incoming + "/package"
	receipt  = "install.json"
)

type options struct {
	project, trust string
	digest, repair bool
}

func parse(args []string) (options, error) {
	var o options
	flags := flag.NewFlagSet("install", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	// F5 of t-10299PGG: the flag package keeps the last of a repeated option, which hides a typo; refuse it.
	repeated, seen := false, map[string]bool{}
	text := func(name string, dst *string) {
		flags.Func(name, "", func(v string) error {
			repeated, seen[name] = repeated || seen[name], true
			*dst = v
			return nil
		})
	}
	on := func(name string, dst *bool) {
		flags.BoolFunc(name, "", func(v string) (err error) {
			repeated, seen[name] = repeated || seen[name], true
			*dst, err = strconv.ParseBool(v)
			return err
		})
	}
	text("project", &o.project)
	text("trust-sha256", &o.trust)
	on("digest", &o.digest)
	on("after-cut", &o.repair)
	err := flags.Parse(args)
	if repeated {
		return o, local.Usage("use each option once", Usage)
	}
	if err != nil {
		return o, local.Usage(err.Error(), Usage)
	}
	if flags.NArg() != 0 || !o.valid() {
		return o, local.Usage("name --digest, or --project and --trust-sha256 with a 64-digit hex digest", Usage)
	}
	return o, nil
}

func (o options) valid() bool {
	if o.digest {
		return o.project == "" && o.trust == "" && !o.repair
	}
	return o.project != "" && validDigest(o.trust)
}

func validDigest(value string) bool {
	digest, err := hex.DecodeString(value)
	return err == nil && len(digest) == 32
}

// Run verifies the source before opening the project and installs the trusted copy.
func Run(pkg, version string, args []string, out io.Writer) (err error) {
	o, err := parse(args)
	if err != nil {
		return err
	}
	source, err := os.OpenRoot(pkg)
	if err != nil {
		return local.PackageDefect("package unreadable: " + err.Error())
	}
	defer func() { err = errors.Join(err, source.Close()) }()
	digest, err := tree(source, nil)
	if err != nil {
		return local.PackageDefect("package unreadable: " + err.Error())
	}
	if o.digest {
		_, err = fmt.Fprintln(out, digest)
		return err
	}
	if !strings.EqualFold(o.trust, digest) {
		return errors.New("package digest differs from the approved digest; use the independently verified release copy")
	}
	if _, active := os.LookupEnv("FACTORY_STORY"); active {
		return errors.New("install outside a launch, from a terminal")
	}
	if version == "" || strings.ContainsAny(version, "\r\n") {
		return local.PackageDefect("the executable has no version line")
	}
	return runInstall(source, version, digest, o, out)
}

func runInstall(source *os.Root, version, digest string, o options, out io.Writer) (err error) {
	project, err := paths.Canon(o.project)
	if err != nil {
		return err
	}
	src, err := paths.Canon(source.Name())
	if err != nil {
		return err
	}
	workPath := filepath.Join(project, marker)
	dest := filepath.Join(workPath, current)
	srcIn, err := within(src, workPath)
	if err != nil {
		return err
	}
	workIn, err := within(workPath, src)
	if err != nil {
		return err
	}
	same, err := samePath(src, dest)
	if err != nil {
		return err
	}
	if srcIn || (workIn && !same) {
		return errors.New("use a release copy outside the project's work root, or its installed copy")
	}
	work, err := openWork(project)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, work.Close()) }()
	result, err := install(work, source, version, digest, o, project, same)
	if err != nil {
		return err
	}
	return result.print(out, version, project)
}

func within(root, path string) (bool, error) {
	_, inside, err := paths.Rel(root, path)
	return inside, err
}

func samePath(a, b string) (bool, error) {
	rel, inside, err := paths.Rel(a, b)
	return inside && rel == ".", err
}
