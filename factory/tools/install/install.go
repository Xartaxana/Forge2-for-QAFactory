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
	"strings"
)

const (
	marker   = ".light-factory"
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
	flags.StringVar(&o.project, "project", "", "project folder")
	flags.StringVar(&o.trust, "trust-sha256", "", "independently approved package digest")
	flags.BoolVar(&o.digest, "digest", false, "show this copy's digest")
	flags.BoolVar(&o.repair, "after-cut", false, "recover after confirming no installer is active")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	if flags.NArg() != 0 || !o.valid() {
		return o, errors.New("use factory install --project <folder> --trust-sha256 <approved digest> [--after-cut], or factory install --digest")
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
		return err
	}
	defer func() { err = errors.Join(err, source.Close()) }()
	digest, err := tree(source, nil)
	if err != nil {
		return err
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
		return errors.New("install requires the executable's version line")
	}
	return runInstall(source, version, digest, o, out)
}

func runInstall(source *os.Root, version, digest string, o options, out io.Writer) (err error) {
	project, err := canonical(o.project)
	if err != nil {
		return err
	}
	src, err := canonical(source.Name())
	if err != nil {
		return err
	}
	workPath := filepath.Join(project, marker)
	dest := filepath.Join(workPath, current)
	if within(src, workPath) || (within(workPath, src) && !samePath(src, dest)) {
		return errors.New("use a release copy outside the project's work root, or its installed copy")
	}
	work, err := openWork(project)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, work.Close()) }()
	result, err := install(work, source, version, digest, o, project, samePath(src, dest))
	if err != nil {
		return err
	}
	return result.print(out, version, project)
}

func canonical(path string) (string, error) {
	full, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(full)
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && filepath.IsLocal(rel)
}

func samePath(a, b string) bool {
	rel, err := filepath.Rel(a, b)
	return err == nil && rel == "."
}
