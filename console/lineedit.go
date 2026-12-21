package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

// A small line editor: arrows, history, Tab completion, Ctrl+A/E/U/W/L.
// Standard library only. Falls back to plain line reading when stdin is not a terminal.
type editor struct {
	in       *bufio.Reader
	history  []string
	histFile string
	complete func(before string) []string
}

func ioctlTermios(fd uintptr, req uintptr, t *syscall.Termios) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(unsafe.Pointer(t))); e != 0 {
		return e
	}
	return nil
}

func stdinIsTerminal() bool {
	var t syscall.Termios
	return ioctlTermios(os.Stdin.Fd(), syscall.TCGETS, &t) == nil
}

func newEditor(in *bufio.Reader, histFile string) *editor {
	e := &editor{in: in, histFile: histFile}
	if b, err := os.ReadFile(histFile); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if strings.TrimSpace(l) != "" {
				e.history = append(e.history, l)
			}
		}
	}
	return e
}

func (e *editor) remember(lineIn string) {
	lineIn = strings.TrimSpace(lineIn)
	if lineIn == "" || (len(e.history) > 0 && e.history[len(e.history)-1] == lineIn) {
		return
	}
	e.history = append(e.history, lineIn)
	if len(e.history) > 500 {
		e.history = e.history[len(e.history)-500:]
	}
	_ = os.WriteFile(e.histFile, []byte(strings.Join(e.history, "\n")+"\n"), 0o600)
}

func (e *editor) ReadLine(prompt string) (string, error) {
	if !stdinIsTerminal() {
		fmt.Print(prompt)
		s, err := e.in.ReadString('\n')
		if err != nil && s == "" {
			return "", err
		}
		return strings.TrimRight(s, "\r\n"), nil
	}

	fd := os.Stdin.Fd()
	var orig syscall.Termios
	if err := ioctlTermios(fd, syscall.TCGETS, &orig); err != nil {
		return "", err
	}
	raw := orig
	raw.Lflag &^= syscall.ICANON | syscall.ECHO | syscall.ISIG | syscall.IEXTEN
	raw.Iflag &^= syscall.ICRNL | syscall.IXON
	raw.Cc[syscall.VMIN], raw.Cc[syscall.VTIME] = 1, 0
	if err := ioctlTermios(fd, syscall.TCSETS, &raw); err != nil {
		return "", err
	}
	defer ioctlTermios(fd, syscall.TCSETS, &orig)

	var buf []rune
	pos := 0
	hist := len(e.history)
	draft := ""

	redraw := func() {
		fmt.Print("\r\033[K" + prompt + string(buf))
		if back := len(buf) - pos; back > 0 {
			fmt.Printf("\033[%dD", back)
		}
	}
	setLine := func(s string) { buf = []rune(s); pos = len(buf); redraw() }
	redraw()

	b := make([]byte, 64)
	for {
		n, err := os.Stdin.Read(b)
		if err != nil {
			return "", err
		}
		in := b[:n]
		for len(in) > 0 {
			c := in[0]
			switch {
			case c == '\r' || c == '\n':
				fmt.Print("\r\n")
				s := string(buf)
				e.remember(s)
				return s, nil
			case c == 3: // Ctrl+C: drop the line
				fmt.Print("^C\r\n")
				return "", nil
			case c == 4: // Ctrl+D
				if len(buf) == 0 {
					fmt.Print("\r\n")
					return "", io.EOF
				}
				if pos < len(buf) {
					buf = append(buf[:pos], buf[pos+1:]...)
					redraw()
				}
			case c == 127 || c == 8:
				if pos > 0 {
					buf = append(buf[:pos-1], buf[pos:]...)
					pos--
					redraw()
				}
			case c == 1:
				pos = 0
				redraw()
			case c == 5:
				pos = len(buf)
				redraw()
			case c == 21: // Ctrl+U
				buf = buf[pos:]
				pos = 0
				redraw()
			case c == 23: // Ctrl+W
				i := pos
				for i > 0 && buf[i-1] == ' ' {
					i--
				}
				for i > 0 && buf[i-1] != ' ' {
					i--
				}
				buf = append(buf[:i], buf[pos:]...)
				pos = i
				redraw()
			case c == 12: // Ctrl+L
				fmt.Print("\033[H\033[2J")
				redraw()
			case c == 9: // Tab
				e.tab(&buf, &pos, prompt)
				redraw()
			case c == 27: // escape sequences
				seq := string(in)
				consumed := 1
				switch {
				case strings.HasPrefix(seq, "\033[A") || strings.HasPrefix(seq, "\033OA"):
					if hist > 0 {
						if hist == len(e.history) {
							draft = string(buf)
						}
						hist--
						setLine(e.history[hist])
					}
					consumed = 3
				case strings.HasPrefix(seq, "\033[B") || strings.HasPrefix(seq, "\033OB"):
					if hist < len(e.history) {
						hist++
						if hist == len(e.history) {
							setLine(draft)
						} else {
							setLine(e.history[hist])
						}
					}
					consumed = 3
				case strings.HasPrefix(seq, "\033[C") || strings.HasPrefix(seq, "\033OC"):
					if pos < len(buf) {
						pos++
						redraw()
					}
					consumed = 3
				case strings.HasPrefix(seq, "\033[D") || strings.HasPrefix(seq, "\033OD"):
					if pos > 0 {
						pos--
						redraw()
					}
					consumed = 3
				case strings.HasPrefix(seq, "\033[H") || strings.HasPrefix(seq, "\033OH"):
					pos = 0
					redraw()
					consumed = 3
				case strings.HasPrefix(seq, "\033[F") || strings.HasPrefix(seq, "\033OF"):
					pos = len(buf)
					redraw()
					consumed = 3
				case strings.HasPrefix(seq, "\033[3~"):
					if pos < len(buf) {
						buf = append(buf[:pos], buf[pos+1:]...)
						redraw()
					}
					consumed = 4
				default:
					// skip an unknown CSI sequence
					if len(seq) > 1 && seq[1] == '[' {
						consumed = 2
						for consumed < len(seq) && !(seq[consumed] >= 0x40 && seq[consumed] <= 0x7e) {
							consumed++
						}
						consumed++
					}
				}
				if consumed > len(in) {
					consumed = len(in)
				}
				in = in[consumed:]
				continue
			case c >= 32:
				r, size := utf8.DecodeRune(in)
				buf = append(buf[:pos], append([]rune{r}, buf[pos:]...)...)
				pos++
				redraw()
				in = in[size:]
				continue
			}
			in = in[1:]
		}
	}
}

// tab completes the word under the cursor, or lists the choices.
func (e *editor) tab(buf *[]rune, pos *int, prompt string) {
	if e.complete == nil {
		return
	}
	before := string((*buf)[:*pos])
	cands := e.complete(before)
	if len(cands) == 0 {
		fmt.Print("\a")
		return
	}
	start := strings.LastIndex(before, " ") + 1
	word := before[start:]
	common := cands[0]
	for _, c := range cands[1:] {
		for !strings.HasPrefix(c, common) {
			common = common[:len(common)-1]
		}
	}
	insert := ""
	if len(common) > len(word) {
		insert = common[len(word):]
	}
	if len(cands) == 1 {
		insert += " "
	}
	if insert != "" {
		rs := []rune(insert)
		*buf = append((*buf)[:*pos], append(rs, (*buf)[*pos:]...)...)
		*pos += len(rs)
		return
	}
	sort.Strings(cands)
	fmt.Print("\r\n" + paint(cGray, strings.Join(cands, "   ")) + "\r\n")
}

// completer builds Tab suggestions from the loaded catalog.
func (a *App) completer(before string) []string {
	f := strings.Fields(before)
	if strings.HasSuffix(before, " ") || len(f) == 0 {
		f = append(f, "")
	}
	word := strings.ToLower(f[len(f)-1])
	var pool []string
	nodeNames := func() []string {
		var out []string
		if a.cat != nil {
			for _, n := range a.cat.Nodes {
				out = append(out, strings.ToLower(n.Name))
			}
		}
		return out
	}
	switch len(f) {
	case 1:
		pool = append([]string{"nodes", "my", "help", "system", "other", "hardware", "refresh", "about", "clear", "exit",
			"install", "delete", "update", "logs", "status", "info", "view", "history"}, nodeNames()...)
		if a.current != nil {
			pool = append(pool, "back")
			pool = append(pool, a.current.actionNames()...)
		} else if a.cat != nil {
			for _, n := range a.cat.Nodes {
				pool = append(pool, n.actionNames()...)
			}
		}
	case 2:
		switch strings.ToLower(f[0]) {
		case "install", "delete", "remove", "update", "logs", "status", "info", "check", "view":
			if a.current != nil && strings.ToLower(f[0]) == "view" {
				pool = append(pool, a.current.actionNames()...)
			}
			pool = append(pool, nodeNames()...)
		default:
			// an extra action such as "vouchers": suggest the nodes that have it
			if a.cat != nil {
				for _, n := range a.cat.Nodes {
					if _, has := n.Actions[strings.ToLower(f[0])]; has {
						pool = append(pool, strings.ToLower(n.Name))
					}
				}
			}
		case "system", "sys":
			if a.cat == nil {
				break
			}
			for _, c := range a.cat.System {
				pool = append(pool, c.Name)
			}
		case "other", "tools":
			if a.cat == nil {
				break
			}
			for _, s := range a.cat.Other {
				pool = append(pool, s.Name)
			}
		}
	case 3:
		if strings.ToLower(f[0]) == "view" && a.cat != nil {
			if n := a.cat.Find(f[1]); n != nil {
				pool = n.actionNames()
			}
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, p := range pool {
		if strings.HasPrefix(p, word) && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}
