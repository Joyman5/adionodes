package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

// Text banner with the site name in a generic figlet font (ANSI Shadow / Slant).
// It is a typographic header, not a copy of the official airdrops.io logo.
var bannerWide = []string{
	" █████╗ ██╗██████╗ ██████╗ ██████╗  ██████╗ ██████╗ ███████╗   ██╗ ██████╗",
	"██╔══██╗██║██╔══██╗██╔══██╗██╔══██╗██╔═══██╗██╔══██╗██╔════╝   ██║██╔═══██╗",
	"███████║██║██████╔╝██║  ██║██████╔╝██║   ██║██████╔╝███████╗   ██║██║   ██║",
	"██╔══██║██║██╔══██╗██║  ██║██╔══██╗██║   ██║██╔═══╝ ╚════██║   ██║██║   ██║",
	"██║  ██║██║██║  ██║██████╔╝██║  ██║╚██████╔╝██║     ███████║██╗██║╚██████╔╝",
	"╚═╝  ╚═╝╚═╝╚═╝  ╚═╝╚═════╝ ╚═╝  ╚═╝ ╚═════╝ ╚═╝     ╚══════╝╚═╝╚═╝ ╚═════╝",
}

var bannerNarrow = []string{
	"    ___    ________  ____  ____  ____  ____  _____   ________",
	"   /   |  /  _/ __ \\/ __ \\/ __ \\/ __ \\/ __ \\/ ___/  /  _/ __ \\",
	"  / /| |  / // /_/ / / / / /_/ / / / / /_/ /\\__ \\   / // / / /",
	" / ___ |_/ // _, _/ /_/ / _, _/ /_/ / ____/___/ / _/ // /_/ /",
	"/_/  |_/___/_/ |_/_____/_/ |_|\\____/_/    /____(_)___/\\____/",
}

// Blue to cyan gradient, one 256-colour step per banner row.
var gradient = []int{27, 33, 39, 45, 51, 87}

func termWidth() int {
	var ws struct{ Row, Col, X, Y uint16 }
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, os.Stdout.Fd(), uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&ws))); e == 0 && ws.Col > 0 {
		return int(ws.Col)
	}
	if c, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && c > 0 {
		return c
	}
	return 80
}

func banner() {
	lines := bannerWide
	w := termWidth()
	if w < 80 {
		lines = bannerNarrow
	}
	fmt.Println()
	if w < 64 {
		fmt.Println("  " + paint(cBold+cBlue, "AIRDROPS.IO"))
	} else {
		for i, l := range lines {
			if cReset == "" {
				fmt.Println("  " + l)
				continue
			}
			fmt.Printf("  \033[1;38;5;%dm%s\033[0m\n", gradient[i%len(gradient)], l)
		}
	}
	sub := "nodes console  v" + version
	fmt.Println("  " + paint(cGray, strings.Repeat(" ", 2)) + paint(cBold, sub) + paint(cGray, "  ·  run testnet and airdrop nodes from one place"))
	fmt.Println("  " + paint(cGray, line(min(w-4, 75))))
}
