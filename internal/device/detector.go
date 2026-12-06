package device

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"syscall"
)

// DeviceInfo berisi metrik perangkat yang diperlukan untuk rekomendasi model.
type DeviceInfo struct {
	RAMTotalGB     float64 // total RAM (GB)
	RAMAvailableGB float64 // RAM tersedia (GB)
	CPUCount       int     // jumlah core CPU
	Architecture   string  // "arm64", "amd64", dll.
	StorageFreeGB  float64 // ruang disket tersedia (GB)
}

// parseMemInfo membaca /proc/meminfo dan mengembalikan RAM dalam GB.
func parseMemInfo(r io.Reader) (*memInfo, error) {
	scanner := bufio.NewScanner(r)
	var totalKB, availKB int64
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "MemTotal:") {
			fmt.Sscanf(line, "MemTotal: %d kB", &totalKB)
		} else if strings.HasPrefix(line, "MemAvailable:") {
			fmt.Sscanf(line, "MemAvailable: %d kB", &availKB)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	// totalKB is in kB -> convert to GB: divide by 1024*1024
	return &memInfo{
		RAMTotalGB:     float64(totalKB) / 1024.0 / 1024.0,
		RAMAvailableGB: float64(availKB) / 1024.0 / 1024.0,
	}, nil
}

type memInfo struct {
	RAMTotalGB     float64
	RAMAvailableGB float64
}

// CPU count dari /proc/cpuinfo (setiap baris "processor")
func parseCPUCount(data []byte) int {
	count := 0
	lines := strings.Split(string(data), "\n")
	for _, l := range lines {
		if strings.HasPrefix(l, "processor") {
			count++
		}
	}
	return count
}

// Detect mengembalikan informasi perangkat.
func Detect() (*DeviceInfo, error) {
	// RAM
	memFile, err := os.Open("/proc/meminfo")
	if err != nil {
		return nil, err
	}
	defer memFile.Close()
	mem, err := parseMemInfo(memFile)
	if err != nil {
		return nil, err
	}

	// CPU
	cpuData, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return nil, err
	}
	cpuCount := parseCPUCount(cpuData)

	// Architecture
	arch := runtime.GOARCH

	// Storage (home directory)
	var fs syscall.Statfs_t
	home := "/data/data/com.termux/files/home"
	if err := syscall.Statfs(home, &fs); err != nil {
		home = "/root"
		if err := syscall.Statfs(home, &fs); err != nil {
			return nil, err
		}
	}
	freeBlocks := fs.Bfree
	freeGB := float64(freeBlocks) * float64(fs.Bsize) / 1e9

	return &DeviceInfo{
		RAMTotalGB:     mem.RAMTotalGB,
		RAMAvailableGB: mem.RAMAvailableGB,
		CPUCount:       cpuCount,
		Architecture:   arch,
		StorageFreeGB:  freeGB,
	}, nil
}
