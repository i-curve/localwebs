package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

const (
	appID      = 65532
	dataDir    = "/data"
	configName = "config.json"
)

func setOwnerMode(fd int, st syscall.Stat_t, mode uint32) error {
	if st.Uid != appID || st.Gid != appID {
		if err := syscall.Fchown(fd, appID, appID); err != nil {
			return err
		}
	}
	if st.Mode&07777 != mode {
		return syscall.Fchmod(fd, mode)
	}
	return nil
}

func prepareData(path string) error {
	dir, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer syscall.Close(dir)

	var st syscall.Stat_t
	if err := syscall.Fstat(dir, &st); err != nil {
		return err
	}
	if st.Uid != appID || st.Gid != appID || st.Mode&0700 != 0700 {
		if err := setOwnerMode(dir, st, 0700); err != nil {
			return err
		}
	}

	fd, err := unix.Openat(dir, configName, unix.O_PATH|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if errors.Is(err, syscall.ENOENT) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%s: %w", configName, err)
	}
	defer syscall.Close(fd)
	if err := syscall.Fstat(fd, &st); err != nil {
		return fmt.Errorf("%s: %w", configName, err)
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Nlink != 1 {
		return fmt.Errorf("%s must be a regular file with no other hard links", configName)
	}
	if st.Uid == appID && st.Gid == appID && st.Mode&07777 == 0600 {
		return nil
	}

	// Reopen the checked inode, not the name in the potentially shared mount.
	file, err := syscall.Open(fmt.Sprintf("/proc/self/fd/%d", fd), syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("%s: %w", configName, err)
	}
	defer syscall.Close(file)
	if err := setOwnerMode(file, st, 0600); err != nil {
		return fmt.Errorf("%s: %w", configName, err)
	}
	return nil
}

func dropPrivileges() error {
	if err := syscall.Setgroups(nil); err != nil {
		return err
	}
	if err := syscall.Setgid(appID); err != nil {
		return err
	}
	return syscall.Setuid(appID)
}

func main() {
	if os.Geteuid() == 0 {
		path := os.Getenv("LOCALWEBS_CONFIG_FILE")
		if path == "" || filepath.Clean(path) == filepath.Join(dataDir, configName) {
			if err := prepareData(dataDir); err != nil {
				log.Fatalf("prepare %s for localwebs: %v", dataDir, err)
			}
		}
		if err := dropPrivileges(); err != nil {
			log.Fatalf("drop localwebs privileges: %v", err)
		}
	}
	if err := syscall.Exec("/localwebs", append([]string{"/localwebs"}, os.Args[1:]...), os.Environ()); err != nil {
		log.Fatalf("start localwebs: %v", err)
	}
}
