package idevice

import (
	"context"
	"fmt"
	"path"
	"strings"
)

const appPrefix = "app:"

// AppPath names a file in an app's shared storage, in the form Pull accepts.
func AppPath(bundle, remote string) string { return appPrefix + bundle + ":" + remote }

// target returns the afcclient arguments and path that reach remote, which is
// either a media-partition path or one built by AppPath.
func target(udid, remote string) ([]string, string) {
	args := []string{"-u", udid}
	if rest, ok := strings.CutPrefix(remote, appPrefix); ok {
		bundle, p, _ := strings.Cut(rest, ":")
		args, remote = append(args, "--documents", bundle), p
	}
	return args, "/" + strings.TrimPrefix(remote, "/")
}

// AppFiles lists the files (not directories) in one folder of an app's shared
// storage. Read-only, like everything else here.
func AppFiles(ctx context.Context, udid, bundle, dir string) ([]Entry, error) {
	args, p := target(udid, AppPath(bundle, dir))
	out, err := run(ctx, "afcclient", append(args, "ls", p)...)
	if err != nil {
		return nil, err
	}
	if strings.Contains(out, "Error:") {
		return nil, fmt.Errorf("%s: %s", dir, lastLine(out))
	}
	var files []Entry
	for _, name := range strings.Split(out, "\n") {
		name = strings.TrimSpace(name)
		if name == "" || name == "." || name == ".." {
			continue
		}
		info, err := run(ctx, "afcclient", append(args, "info", path.Join(p, name))...)
		if err != nil {
			return nil, err
		}
		e, err := parseInfo(info)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if !e.Dir {
			e.Name = name
			files = append(files, e)
		}
	}
	return files, nil
}
