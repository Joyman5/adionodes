package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type SysInfo struct {
	Hostname, OS, Kernel, CPUModel string
	Cores                          int
	RAMTotalGB, RAMFreeGB          float64
	DiskTotalGB, DiskFreeGB        float64
	Uptime                         time.Duration
}

func readSysInfo() SysInfo {
	var s SysInfo
	s.Hostname, _ = os.Hostname()
	s.Cores = runtime.NumCPU()
	s.OS = runtime.GOOS
	if f, err := os.Open("/etc/os-release"); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if v, found := strings.CutPrefix(sc.Text(), "PRETTY_NAME="); found {
				s.OS = strings.Trim(v, `"`)
			}
		}
		f.Close()
	}
	if b, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		s.Kernel = strings.TrimSpace(string(b))
	}
	if f, err := os.Open("/proc/cpuinfo"); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if k, v, found := strings.Cut(sc.Text(), ":"); found && strings.TrimSpace(k) == "model name" {
				s.CPUModel = strings.TrimSpace(v)
				break
			}
		}
		f.Close()
	}
	if f, err := os.Open("/proc/meminfo"); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			fields := strings.Fields(sc.Text())
			if len(fields) < 2 {
				continue
			}
			kb, _ := strconv.ParseFloat(fields[1], 64)
			switch fields[0] {
			case "MemTotal:":
				s.RAMTotalGB = kb / 1024 / 1024
			case "MemAvailable:":
				s.RAMFreeGB = kb / 1024 / 1024
			}
		}
		f.Close()
	}
	var st syscall.Statfs_t
	if syscall.Statfs("/", &st) == nil {
		s.DiskTotalGB = float64(st.Blocks) * float64(st.Bsize) / 1e9
		s.DiskFreeGB = float64(st.Bavail) * float64(st.Bsize) / 1e9
	}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			sec, _ := strconv.ParseFloat(f[0], 64)
			s.Uptime = time.Duration(sec) * time.Second
		}
	}
	return s
}

func fmtUptime(d time.Duration) string {
	days := int(d.Hours()) / 24
	h := int(d.Hours()) % 24
	m := int(d.Minutes()) % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, h, m)
	}
	return fmt.Sprintf("%dh %dm", h, m)
}

var firstNumber = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*(TB|GB)?`)

// need extracts the number from strings like "16 CPU", "32 GB RAM", "1 TB NVMe".
func need(s string) (float64, bool) {
	m := firstNumber.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	v, _ := strconv.ParseFloat(m[1], 64)
	if strings.EqualFold(m[2], "TB") {
		v *= 1000
	}
	return v, true
}

// fit compares the server to a node's requirements. Disk is checked against free space.
type fitResult struct {
	CPU, RAM, Disk int // 1 ok, 0 unknown, -1 short
}

func (r fitResult) all() int {
	worst := 1
	for _, v := range []int{r.CPU, r.RAM, r.Disk} {
		if v < worst {
			worst = v
		}
	}
	return worst
}

func checkFit(n *Node, s SysInfo) fitResult {
	cmp := func(have float64, req string, tolerance float64) int {
		v, okv := need(req)
		if !okv {
			return 0
		}
		if have+tolerance >= v {
			return 1
		}
		return -1
	}
	return fitResult{
		CPU:  cmp(float64(s.Cores), n.CPU, 0),
		RAM:  cmp(s.RAMTotalGB, n.RAM, 0.6), // providers report a little under the plan size
		Disk: cmp(s.DiskFreeGB, n.Disk, 0),
	}
}

func fitMark(v int) string {
	switch v {
	case 1:
		return "✓"
	case -1:
		return "✗"
	}
	return "?"
}
