// Package idevice is a thin wrapper around the libimobiledevice CLI tools
// (idevice_id, ideviceinfo, afcclient). Moira only ever READS from the phone:
// nothing here can create, modify or delete files on the device.
package idevice

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Device struct {
	UDID string
	Name string
}

// List returns USB-connected, paired devices.
func List(ctx context.Context) ([]Device, error) {
	out, err := run(ctx, "idevice_id", "-l")
	if err != nil {
		return nil, err
	}
	var devs []Device
	for _, udid := range strings.Fields(out) {
		name, _ := run(ctx, "ideviceinfo", "-u", udid, "-k", "DeviceName")
		devs = append(devs, Device{UDID: udid, Name: strings.TrimSpace(name)})
	}
	return devs, nil
}

// Pull copies remote (a path under the phone's Media directory, e.g.
// "DCIM/100APPLE/IMG_0001.HEIC") to local. afcclient exits 0 even when the
// remote file is missing, so callers must verify the result with Stat/size.
func Pull(ctx context.Context, udid, remote, local string) error {
	// afcclient runs inside the destination folder and gets a bare file name:
	// Windows builds of it can mangle non-ASCII characters (an album title, say)
	// in a full path passed as an argument.
	args, p := target(udid, remote)
	out, err := runIn(ctx, filepath.Dir(local), "afcclient", append(args, "get", p, filepath.Base(local))...)
	if err != nil {
		return err
	}
	if strings.Contains(out, "Error:") {
		return fmt.Errorf("%s: %s", remote, lastLine(out))
	}
	if _, err := os.Stat(local); err != nil {
		return fmt.Errorf("%s: not transferred", remote)
	}
	return nil
}

func run(ctx context.Context, name string, args ...string) (string, error) {
	return runIn(ctx, "", name, args...)
}

// toolPath prefers a copy of the tool sitting next to the moira executable, so
// a folder holding moira.exe and the libimobiledevice files works without
// touching PATH.
func toolPath(name string) string {
	if exe, err := os.Executable(); err == nil {
		if p, err := exec.LookPath(filepath.Join(filepath.Dir(exe), name)); err == nil {
			return p
		}
	}
	return name
}

func runIn(ctx context.Context, dir, name string, args ...string) (string, error) {
	var buf bytes.Buffer
	path := toolPath(name)
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = &buf, &buf
	if err := cmd.Run(); err != nil {
		if _, lookErr := exec.LookPath(path); lookErr != nil {
			return "", fmt.Errorf("%s not found: install libimobiledevice (see README)", name)
		}
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, lastLine(buf.String()))
	}
	return buf.String(), nil
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
