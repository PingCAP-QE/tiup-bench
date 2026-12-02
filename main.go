package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func bin(name string) (string, error) {
	switch name {
	case "go-tpc", "go-ycsb":
	default:
		return "", fmt.Errorf("unknown benchmark binary: %q", name)
	}

	// The release bundles both binaries beside tiup-bench. Do not use the
	// environment to select their location.
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate tiup-bench executable: %w", err)
	}
	if !filepath.IsAbs(exe) {
		return "", fmt.Errorf("tiup-bench executable path is not absolute: %q", exe)
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", fmt.Errorf("resolve tiup-bench executable: %w", err)
	}
	installDir := filepath.Dir(exe)

	path, err := filepath.EvalSymlinks(filepath.Join(installDir, name))
	if err != nil {
		return "", fmt.Errorf("resolve benchmark binary %q: %w", name, err)
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("benchmark binary %q path is not absolute: %q", name, path)
	}
	rel, err := filepath.Rel(installDir, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("benchmark binary %q resolves outside installation directory: %q", name, path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("stat benchmark binary %q: %w", name, err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return "", fmt.Errorf("benchmark binary %q is not an executable regular file: %q", name, path)
	}
	return path, nil
}

func execute(name string, args []string) error {
	path, err := bin(name)
	if err != nil {
		return err
	}
	cmd := exec.Command(path, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func run(args []string) error {
	bench := args[0]
	switch bench {
	case "ch", "rawsql", "tpcc", "tpch":
		return execute("go-tpc", append([]string{bench}, args[1:]...))
	case "ycsb":
		return execute("go-ycsb", args[1:])
	default:
		kind := "bench command"
		if strings.HasPrefix(bench, "-") {
			kind = "flags"
		}
		return fmt.Errorf("unknown %s: %s", kind, bench)
	}
}

func help() {
	msg := `Usage: tiup bench {ch/rawsql/tpcc/tpch/ycsb} [flags]`
	if len(os.Getenv("TIUP_COMPONENT_INSTALL_DIR")) == 0 {
		msg = strings.Replace(msg, "tiup bench", os.Args[0], 1)
	}
	fmt.Println(msg)
}

func main() {
	if len(os.Args) == 1 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		help()
		return
	}
	if err := run(os.Args[1:]); err != nil {
		if execErr, ok := err.(*exec.ExitError); ok {
			os.Exit(execErr.ExitCode())
		}
		help()
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
