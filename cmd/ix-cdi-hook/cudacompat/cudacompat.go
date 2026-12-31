/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
**/

package cudacompat

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/internal/oci"
	"github.com/Masterminds/semver/v3"
	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

const (
	defaultCudaCompatPath = "/usr/local/cuda/compat"
	// cudaCompatLdsoconfdFilenamePattern specifies the pattern for the filename
	// in ld.so.conf.d that includes a reference to the CUDA compat path.
	cudaCompatLdsoconfdFilenamePattern = "00-compat-*.conf"
)

type options struct {
	cudaCompatContainerRoot string
	hostDriverVersion       string
	hostCudaVersion         string
	containerSpec           string
}

// NOTE ix has not yet implemented compat in sdk 5.0.0
// NewCommand constructs the enable-cuda-compat hook command.
func NewCommand() *cli.Command {
	cfg := &options{}
	return &cli.Command{
		Name:  "enable-cuda-compat",
		Usage: "Ensure the folder containing CUDA compat libraries is added to the ldconfig search path if required",
		Action: func(_ *cli.Context) error {
			return run(cfg)
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        "host-driver-version",
				Usage:       "Host driver version. If the CUDA compat libraries detected in the container do not have a higher MAJOR version, the hook is a no-op",
				Destination: &cfg.hostDriverVersion,
			},
			&cli.StringFlag{
				Name:        "host-cuda-version",
				Usage:       "CUDA version supported by the host driver",
				Destination: &cfg.hostCudaVersion,
			},
			&cli.StringFlag{
				Name:        "cuda-compat-container-root",
				Usage:       "Folder in which CUDA compat libraries are located in the container",
				Value:       defaultCudaCompatPath,
				Destination: &cfg.cudaCompatContainerRoot,
			},
			&cli.StringFlag{
				Name:        "container-spec",
				Usage:       "Path to the OCI container state; empty or '-' reads from STDIN",
				Destination: &cfg.containerSpec,
				Hidden:      true,
			},
		},
	}
}

func run(o *options) error {
	// If neither the host driver version nor the host cuda version is specified
	// the hook is a no-op.
	if o.hostDriverVersion == "" && o.hostCudaVersion == "" {
		log.Debugf("neither host-driver-version nor host-cuda-version was specified; skipping")
		return nil
	}

	state, err := oci.LoadContainerState(o.containerSpec)
	if err != nil {
		return fmt.Errorf("failed to load container state: %w", err)
	}

	containerRootDir, err := state.GetContainerRoot()
	if err != nil {
		return fmt.Errorf("failed to determine container root: %w", err)
	}
	if containerRootDir == "" || filepath.Clean(containerRootDir) == "/" {
		return fmt.Errorf("failed to determine container root: %q", containerRootDir)
	}

	containerRoot, err := newRoot(containerRootDir)
	if err != nil {
		return fmt.Errorf("failed to open container root: %w", err)
	}
	defer containerRoot.Close()

	containerForwardCompatDir, err := getContainerForwardCompatDir(containerRoot, o)
	if err != nil {
		return fmt.Errorf("failed to get container forward compat directory: %w", err)
	}
	if containerForwardCompatDir == "" {
		return nil
	}

	return createLdsoconfdFile(containerRoot, cudaCompatLdsoconfdFilenamePattern, containerForwardCompatDir)
}

func getContainerForwardCompatDir(containerRoot *root, o *options) (string, error) {
	if o.hostDriverVersion == "" && o.hostCudaVersion == "" {
		log.Debugf("Neither a host driver version nor a host CUDA version was specified")
		return "", nil
	}
	if !containerRoot.hasPath(o.cudaCompatContainerRoot) {
		log.Debugf("No CUDA forward compatibility libraries directory in container")
		return "", nil
	}

	libs, err := containerRoot.globFiles(filepath.Join(o.cudaCompatContainerRoot, "libcuda.so.*.*"))
	if err != nil {
		log.Warningf("Failed to find CUDA compat library: %v", err)
		return "", nil
	}

	if len(libs) == 0 {
		log.Debugf("No CUDA forward compatibility libraries in container")
		return "", nil
	}

	if len(libs) != 1 {
		log.Warningf("Unexpected number of CUDA compat libraries in container: %v", libs)
		return "", nil
	}

	libCudaCompatPath := libs[0]

	libCudaCompatFile, err := containerRoot.Open(libCudaCompatPath)
	if err != nil {
		return "", fmt.Errorf("failed to open CUDA compat library %q: %w", libCudaCompatPath, err)
	}
	defer libCudaCompatFile.Close()

	useCompatLibs, err := useCompatLibraries(libCudaCompatFile, o.hostDriverVersion, o.hostCudaVersion)
	if err != nil {
		return "", err
	}
	if !useCompatLibs {
		return "", nil
	}

	resolvedCompatDir := strings.TrimPrefix(filepath.Dir(libCudaCompatPath), containerRoot.Name())
	if !strings.HasPrefix(resolvedCompatDir, "/") {
		resolvedCompatDir = "/" + strings.TrimPrefix(resolvedCompatDir, "/")
	}
	return resolvedCompatDir, nil
}

func useCompatLibraries(libcudaCompatFile *os.File, hostDriverVersion string, hostCUDAVersion string) (bool, error) {
	compatDriverVersion := strings.TrimPrefix(filepath.Base(libcudaCompatFile.Name()), "libcuda.so.")

	compatDriverSemver, err := semver.NewVersion(compatDriverVersion)
	if err != nil {
		log.Warningf("failed to parse compat driver version %q: %v", compatDriverVersion, err)
	}

	hostDriverSemver, err := semver.NewVersion(hostDriverVersion)
	if err != nil {
		log.Warningf("failed to parse host driver version %q: %v", hostDriverVersion, err)
	}

	hostCUDASemver, err := semver.NewVersion(hostCUDAVersion)
	if err != nil {
		log.Warningf("failed to parse host CUDA version %q: %v", hostCUDAVersion, err)
	}

	cudaCompatHeader, err := GetCUDACompatElfHeaderFromReader(libcudaCompatFile)
	if err != nil {
		log.Warningf("failed to get ELF header from CUDA compat library: %v", err)
	}
	if cudaCompatHeader != nil {
		return cudaCompatHeader.UseCompat(compatDriverSemver, hostDriverSemver, hostCUDASemver), nil
	}

	if hostCUDAVersion != "" {
		return false, nil
	}

	if hostDriverSemver == nil || compatDriverSemver == nil {
		return false, nil
	}

	if hostDriverSemver.Major() < compatDriverSemver.Major() {
		return true, nil
	}

	log.Debugf("Compat major version is not greater than the host driver major version (%v >= %v)", hostDriverVersion, compatDriverVersion)
	return false, nil
}

// createLdsoconfdFile creates a file at /etc/ld.so.conf.d/ in the specified root.
func createLdsoconfdFile(root *root, pattern string, dirs ...string) error {
	if len(dirs) == 0 {
		log.Debugf("No directories to add to /etc/ld.so.conf")
		return nil
	}

	ldsoconfdDirPath := "/etc/ld.so.conf.d"
	if err := root.MkdirAll(ldsoconfdDirPath, 0o755); err != nil {
		return fmt.Errorf("failed to create ld.so.conf.d: %w", err)
	}

	configFileName := strings.ReplaceAll(pattern, "*", uuid.NewString())
	configFile, err := root.Create(filepath.Join(ldsoconfdDirPath, configFileName))
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer configFile.Close()

	log.Infof("Adding directories %v to %v", dirs, configFile.Name())

	added := make(map[string]bool)
	for _, dir := range dirs {
		if added[dir] {
			continue
		}
		if _, err := fmt.Fprintf(configFile, "%s\n", dir); err != nil {
			return fmt.Errorf("failed to write to config file: %w", err)
		}
		added[dir] = true
	}

	if err := configFile.Chmod(0o644); err != nil {
		return fmt.Errorf("failed to chmod config file: %w", err)
	}

	return nil
}
