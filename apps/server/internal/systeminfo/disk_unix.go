//go:build linux || darwin

package systeminfo

import "syscall"

func statDisk(path string) (diskUsage, bool) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return diskUsage{}, false
	}
	blockSize := uint64(stat.Bsize)
	total := uint64(stat.Blocks) * blockSize
	free := uint64(stat.Bfree) * blockSize
	available := uint64(stat.Bavail) * blockSize
	if free > total {
		free = total
	}
	return diskUsage{total: total, used: total - free, available: available}, true
}
