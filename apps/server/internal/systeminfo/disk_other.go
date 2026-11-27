//go:build !linux && !darwin

package systeminfo

func statDisk(path string) (diskUsage, bool) {
	return diskUsage{}, false
}
