package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/amadigan/macoby/internal/applog"
)

func init() {
	buildPlan.tasks["pkg"] = task{
		name:   "pkg",
		inputs: []string{"bin/railyard", "share/railyard/linux/kernel", "share/railyard/linux/rootfs.img"},
		run:    buildPlan.buildPkg,
	}
}

func (p *plan) buildPkg(ctx context.Context, t task, arch string) error {
	railyardBin := "bin/railyard"

	if err := p.wait(arch, railyardBin); err != nil {
		return err
	}

	kernel := "share/railyard/linux/kernel"
	if err := p.wait(arch, kernel); err != nil {
		return err
	}

	rootfs := "share/railyard/linux/rootfs.img"
	if err := p.wait(arch, rootfs); err != nil {
		return err
	}

	// Create temporary directory for package contents
	tempDir, err := os.MkdirTemp("", "railyard-pkg-")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// Create directory structure
	binDir := filepath.Join(tempDir, "bin")
	shareDir := filepath.Join(tempDir, "share", "railyard", "linux")

	if err := os.MkdirAll(binDir, 0755); err != nil {
		return fmt.Errorf("failed to create bin directory: %w", err)
	}

	if err := os.MkdirAll(shareDir, 0755); err != nil {
		return fmt.Errorf("failed to create share directory: %w", err)
	}

	// Copy files to package directory
	files := []struct {
		src  string
		dst  string
		mode os.FileMode
	}{
		{
			src:  filepath.Join(p.outputDir, arch, railyardBin),
			dst:  filepath.Join(binDir, "railyard"),
			mode: 0555,
		},
		{
			src:  filepath.Join(p.outputDir, arch, kernel),
			dst:  filepath.Join(shareDir, "kernel"),
			mode: 0444,
		},
		{
			src:  filepath.Join(p.outputDir, arch, rootfs),
			dst:  filepath.Join(shareDir, "rootfs.img"),
			mode: 0444,
		},
	}

	for _, file := range files {
		if err := copyFile(ctx, file.src, file.dst, file.mode); err != nil {
			return fmt.Errorf("failed to copy %s to %s: %w", file.src, file.dst, err)
		}
	}

	// Create the .pkg file using productbuild
	packageArch := packageArchName(arch)
	pkgPath := filepath.Join(p.outputDir, fmt.Sprintf("railyard-%s.pkg", packageArch))

	args := []string{
		"--identifier", fmt.Sprintf("com.amadigan.railyard-%s", packageArch),
		"--version", "1.0", // TODO: Use actual version from git
		"--root", tempDir, "/usr/local",
		pkgPath,
	}

	start := time.Now()
	logf(ctx, applog.LogLevelInfo, "building package %s", pkgPath)

	if p.dryrun {
		logf(ctx, applog.LogLevelInfo, "would run: productbuild %v", args)
		return nil
	}

	cmd := exec.CommandContext(ctx, "productbuild", args...)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("productbuild failed: %w", err)
	}

	duration := time.Since(start)
	logf(ctx, applog.LogLevelInfo, "built package %s in %s", pkgPath, duration)

	return nil
}

func copyFile(ctx context.Context, src, dst string, mode os.FileMode) error {
	start := time.Now()

	srcFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer srcFile.Close()

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dstFile.Close()

	if _, err := srcFile.WriteTo(dstFile); err != nil {
		return fmt.Errorf("failed to copy file content: %w", err)
	}

	duration := time.Since(start)
	logf(ctx, applog.LogLevelInfo, "copied %s to %s with mode %o in %s", src, dst, mode, duration)

	return nil
}
