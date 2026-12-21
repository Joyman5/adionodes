// adionodes: airdrops.io nodes console.
// An interactive shell that loads node scripts (Install/Delete/Update/Logs/Status)
// from a GitHub repo or a local folder and runs them on the server.
package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Set at build time: -ldflags "-X main.defaultRepo=owner/repo -X main.version=1.0.0"
var (
	version       = "1.2.0"
	defaultRepo   = "OWNER/REPO"
	defaultBranch = "main"
)

type App struct {
	raw     Source // GitHub or local folder
	src     Source // raw, checked against the signed manifest
	trust   trustState
	ed      *editor
	home    string
	cat     *Catalog
	sys     SysInfo
	current *Node // node context, nil in the main menu
	log     *log.Logger
	in      *bufio.Reader
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func newApp() *App {
	a := &App{in: bufio.NewReader(os.Stdin)}

	home, _ := os.UserHomeDir()
	a.home = filepath.Join(home, ".adionodes")
	logDir := filepath.Join(a.home, "logs")
	var w io.Writer = io.Discard
	if os.MkdirAll(logDir, 0o700) == nil {
		if f, err := os.OpenFile(filepath.Join(logDir, time.Now().Format("2006-01-02")+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
			w = f
		}
	}
	a.log = log.New(w, "", log.LstdFlags)

	if p := env("ADIONODES_LOCAL_PATH", ""); p != "" {
		a.raw = localSource{root: p}
	} else {
		token := env("ADIONODES_GITHUB_TOKEN", env("GITHUB_TOKEN", ""))
		a.raw = newGitHubSource(env("ADIONODES_REPO", defaultRepo), env("ADIONODES_REF", env("ADIONODES_BRANCH", defaultBranch)), token)
	}
	a.src = a.raw
	a.ed = newEditor(a.in, filepath.Join(a.home, "history"))
	a.ed.complete = a.completer
	a.sys = readSysInfo()
	return a
}

func (a *App) load() {
	vs, err := newVerifiedSource(a.raw)
	if err != nil {
		fail("Scripts from %s were NOT loaded: %v", a.raw.Describe(), err)
		a.log.Printf("TRUST FAIL %v", err)
		a.cat = &Catalog{byKey: map[string]*Node{}}
		return
	}
	a.src, a.trust = vs, vs.state
	cat, err := loadCatalog(a.src)
	if err != nil {
		fail("Could not load scripts from %s: %v", a.src.Describe(), err)
		a.log.Printf("LOAD FAIL %v", err)
		if a.cat == nil {
			a.cat = &Catalog{byKey: map[string]*Node{}}
		}
		return
	}
	a.cat = cat
	a.log.Printf("LOAD ok: %d nodes, %d utility scripts, %d system commands", len(cat.Nodes), len(cat.Other), len(cat.System))
}

func main() {
	initColors()
	a := newApp()
	a.log.Printf("START v%s source=%s", version, a.src.Describe())

	// One-shot mode: adionodes install tempo
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-v", "--version", "version":
			fmt.Println("adionodes", version)
			return
		case "-h", "--help":
			a.help()
			return
		case "keygen":
			exitOn(cmdKeygen(arg(2)))
			return
		case "sign":
			exitOn(cmdSign(arg(2), arg(3)))
			return
		case "verify":
			exitOn(cmdVerify(arg(2)))
			return
		}
		a.load()
		a.exec(strings.Join(os.Args[1:], " "))
		return
	}

	clearScreen()
	header()
	info("Loading scripts from %s", a.raw.Describe())
	a.load()
	a.welcome()

	for {
		lineIn, err := a.ed.ReadLine(a.prompt())
		if err != nil { // Ctrl+D or closed stdin
			fmt.Println()
			a.bye()
			return
		}
		if a.exec(strings.TrimSpace(lineIn)) {
			a.bye()
			return
		}
	}
}

func arg(i int) string {
	if len(os.Args) > i {
		return os.Args[i]
	}
	return ""
}

func exitOn(err error) {
	if err != nil {
		fail("%v", err)
		os.Exit(1)
	}
}

func (a *App) prompt() string {
	if a.current != nil {
		return paint(cBold+cBlue, "adio") + paint(cGray, " › ") + paint(cBold+cCyan, strings.ToLower(a.current.Name)) + paint(cBold, " >>> ")
	}
	return paint(cBold+cBlue, "adio") + paint(cBold, " >>> ")
}

func (a *App) bye() {
	a.log.Printf("EXIT")
	fmt.Println(paint(cGray, "See you on airdrops.io"))
}

// exec runs one command line. Returns true when the console should close.
func (a *App) exec(lineIn string) bool {
	if lineIn == "" {
		return false
	}
	f := strings.Fields(lineIn)
	cmd, args := strings.ToLower(f[0]), f[1:]
	a.log.Printf("CMD %q (context=%s)", lineIn, a.contextName())

	// Actions inside a node context: "install", "logs", ...
	if a.current != nil {
		if _, has := a.current.Actions[cmd]; has && len(args) == 0 {
			a.action(a.current, cmd)
			return false
		}
		switch cmd {
		case "remove":
			if len(args) == 0 {
				a.action(a.current, cmd)
				return false
			}
		case "info", "check":
			if len(args) == 0 {
				a.nodeInfo(a.current)
				return false
			}
		case "view", "cat":
			if len(args) == 1 && isAction(args[0]) {
				a.view(a.current, args[0])
				return false
			}
		case "back", "..", "home", "menu":
			a.current = nil
			return false
		}
	}

	switch cmd {
	case "exit", "quit", "q":
		return true
	case "help", "?", "h":
		a.help()
	case "clear", "cls":
		clearScreen()
		header()
	case "nodes", "list", "ls":
		a.nodes()
	case "hardware", "hw", "server":
		a.hardware()
	case "system", "sys":
		a.system(args)
	case "other", "tools":
		a.other(args)
	case "refresh", "reload":
		info("Reloading scripts from %s", a.src.Describe())
		a.load()
		ok("%d nodes, %d tools, %d system commands", len(a.cat.Nodes), len(a.cat.Other), len(a.cat.System))
	case "about":
		a.about()
	case "my", "installed", "ps":
		a.my()
	case "history":
		for i, h := range a.ed.history[max(0, len(a.ed.history)-20):] {
			fmt.Printf("  %s %s\n", paint(cGray, fmt.Sprintf("%3d", i+1)), h)
		}
	case "view", "cat":
		if len(args) < 2 {
			fail("Usage: view <node> <install|delete|update|logs|status>")
			return false
		}
		n := a.cat.Find(args[0])
		if n == nil {
			fail("Unknown node %q", args[0])
			return false
		}
		a.view(n, args[1])
	case "install", "delete", "remove", "update", "logs", "status", "info", "check":
		if len(args) == 0 {
			fail("Which node? Example: %s %s", cmd, a.exampleNode())
			return false
		}
		n := a.cat.Find(args[0])
		if n == nil {
			fail("Unknown node %q. Type %s to see the list", args[0], paint(cBold, "nodes"))
			return false
		}
		if cmd == "info" || cmd == "check" {
			a.nodeInfo(n)
		} else {
			a.action(n, cmd)
		}
	default:
		if len(args) == 1 {
			if n := a.cat.Find(args[0]); n != nil {
				if _, has := n.Actions[cmd]; has {
					a.action(n, cmd)
					return false
				}
			}
		}
		if n := a.cat.Find(cmd); n != nil {
			a.current = n
			a.nodeInfo(n)
			var bold []string
			for _, act := range n.actionNames() {
				bold = append(bold, paint(cBold, act))
			}
			info("You are in %s. Type %s or %s", paint(cBold, n.Name), strings.Join(bold, ", "), paint(cBold, "back"))
			return false
		}
		fail("Unknown command %q. Type %s", cmd, paint(cBold, "help"))
	}
	return false
}

func (a *App) contextName() string {
	if a.current == nil {
		return "main"
	}
	return a.current.Name
}

func (a *App) exampleNode() string {
	if a.current != nil {
		return strings.ToLower(a.current.Name)
	}
	if a.cat != nil && len(a.cat.Nodes) > 0 {
		return strings.ToLower(a.cat.Nodes[0].Name)
	}
	return "tempo"
}

// ---------- screens ----------

func (a *App) welcome() {
	s := a.sys
	fmt.Println()
	fmt.Printf("  %s %s   %s %d cores   %s %.1f GB   %s %.0f GB free\n",
		paint(cGray, "Server"), paint(cBold, s.Hostname),
		paint(cGray, "CPU"), s.Cores,
		paint(cGray, "RAM"), s.RAMTotalGB,
		paint(cGray, "Disk"), s.DiskFreeGB)
	if a.cat != nil {
		fmt.Printf("  %s %d nodes · %d tools · %d system commands\n", paint(cGray, "Loaded"), len(a.cat.Nodes), len(a.cat.Other), len(a.cat.System))
	}
	fmt.Printf("  %s %s · %s\n", paint(cGray, "Source"), a.src.Describe(), a.trust.label())
	if a.trust != trustSigned {
		fmt.Println("  " + paint(cYellow, "! Scripts are not signed. Fine for a demo, sign them before real use (see README)."))
	}
	fmt.Println()
	fmt.Printf("  Type %s to see nodes, %s for all commands, %s to quit.\n\n", paint(cBold+cCyan, "nodes"), paint(cBold+cCyan, "help"), paint(cBold+cCyan, "exit"))
}

func (a *App) help() {
	section("Main menu")
	rows := [][]string{
		{"nodes", "List nodes with requirements and whether this server fits"},
		{"my", "Nodes installed on this server and their state"},
		{"<node>", "Open a node, for example: " + a.exampleNode()},
		{"install <node>", "Install a node (also: status, logs, update, delete and any extra action the node lists)"},
		{"info <node>", "Requirements of a node compared to this server"},
		{"view <node> <action>", "Read a script before running it"},
		{"system [name]", "Server diagnostics: ports, disk, memory, docker..."},
		{"other [name]", "Utility scripts: Docker, Rust, UFW, server status"},
		{"hardware", "This server: CPU, RAM, disk, OS, uptime"},
		{"refresh", "Reload scripts from the repo"},
		{"about", "Version, script source, commit and signature"},
		{"history", "Last commands (arrows ↑ ↓ and Tab also work)"},
		{"clear", "Clear the screen"},
		{"exit", "Quit"},
	}
	table([]string{"COMMAND", "WHAT IT DOES"}, rows, map[int]func(string) string{0: func(s string) string { return paint(cBold+cCyan, s) }})

	section("Inside a node")
	rows = [][]string{
		{"install", "Install and start the node"},
		{"status", "Is it running, version, sync"},
		{"logs", "Follow logs (Ctrl+C to stop, the console stays open)"},
		{"update", "Update to the latest version"},
		{"delete", "Remove the node (asks first)"},
		{"info", "Requirements and fit check"},
		{"view <action>", "Read the script, for example: view install"},
		{"back", "Return to the main menu"},
	}
	table([]string{"COMMAND", "WHAT IT DOES"}, rows, map[int]func(string) string{0: func(s string) string { return paint(cBold+cCyan, s) }})
	fmt.Println()
	info("One-shot from bash: %s", paint(cBold, "adionodes install "+a.exampleNode()))
	fmt.Println()
}

func (a *App) nodes() {
	if a.cat == nil || len(a.cat.Nodes) == 0 {
		warn("No nodes loaded. Check the repo or type %s", paint(cBold, "refresh"))
		return
	}
	section("Nodes")
	var rows [][]string
	for _, n := range a.cat.Nodes {
		fit := checkFit(n, a.sys)
		acts := n.actionNames()
		rows = append(rows, []string{strings.ToLower(n.Name), dash(n.CPU), dash(n.RAM), dash(n.Disk), dash(n.OS), fitMark(fit.all()), strings.Join(acts, " ")})
	}
	table([]string{"NODE", "CPU", "RAM", "DISK", "OS", "FITS", "ACTIONS"}, rows, map[int]func(string) string{
		0: func(s string) string { return paint(cBold+cCyan, s) },
		5: func(s string) string {
			switch strings.TrimSpace(s) {
			case "✓":
				return paint(cGreen, s)
			case "✗":
				return paint(cRed, s)
			}
			return paint(cGray, s)
		},
		6: func(s string) string { return paint(cGray, s) },
	})
	fmt.Println()
	info("FITS compares CPU cores, total RAM and free disk of this server. Open a node by typing its name.")
	fmt.Println()
}

func dash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

func (a *App) nodeInfo(n *Node) {
	section(n.Name)
	if n.Description != "" {
		fmt.Println("  " + n.Description)
	}
	fit := checkFit(n, a.sys)
	mark := func(v int) string {
		switch v {
		case 1:
			return paint(cGreen, "✓")
		case -1:
			return paint(cRed, "✗")
		}
		return paint(cGray, "?")
	}
	rows := [][]string{
		{"CPU", dash(n.CPU), fmt.Sprintf("%d cores", a.sys.Cores), mark(fit.CPU)},
		{"RAM", dash(n.RAM), fmt.Sprintf("%.1f GB", a.sys.RAMTotalGB), mark(fit.RAM)},
		{"Disk", dash(n.Disk), fmt.Sprintf("%.0f GB free", a.sys.DiskFreeGB), mark(fit.Disk)},
		{"OS", dash(n.OS), a.sys.OS, ""},
	}
	table([]string{"", "NEEDS", "THIS SERVER", ""}, rows, map[int]func(string) string{0: func(s string) string { return paint(cGray, s) }})
	if n.Guide != "" {
		fmt.Println()
		fmt.Println("  " + paint(cGray, "Guide: ") + n.Guide)
	}
	if fit.all() == -1 {
		fmt.Println()
		warn("This server is below the requirements. The node may install but fall behind or crash.")
	}
	fmt.Println()
}

func isAction(s string) bool {
	return s != "" && !strings.ContainsAny(s, "/ ")
}

func (a *App) action(n *Node, act string) {
	if act == "remove" {
		act = "delete"
	}
	path, has := n.Actions[act]
	if !has {
		fail("%s has no %s script", n.Name, act)
		return
	}
	switch act {
	case "install":
		if checkFit(n, a.sys).all() == -1 {
			warn("This server is below the requirements of %s.", n.Name)
			if !a.confirm("Install anyway? [y/N] ") {
				info("Cancelled")
				return
			}
		}
		if !a.review(path) {
			return
		}
	case "update":
		if !a.review(path) {
			return
		}
	case "delete":
		warn("This removes %s and its data from this server.", paint(cBold, n.Name))
		info("To read the script first: %s", paint(cBold, "view "+strings.ToLower(n.Name)+" delete"))
		if !a.confirm(fmt.Sprintf("Type %s to confirm: ", paint(cBold, strings.ToLower(n.Name))), strings.ToLower(n.Name)) {
			info("Cancelled")
			return
		}
	}
	// install, update and delete change the server: one at a time
	if act == "install" || act == "update" || act == "delete" {
		unlock, err := a.lock(n.Name + " " + act)
		if err != nil {
			fail("%v", err)
			return
		}
		defer unlock()
	}
	if err := a.runScript(path); err != nil {
		fail("%v", err)
	}
}

// review asks before a script that changes the server: run, view or cancel.
func (a *App) review(path string) bool {
	for {
		fmt.Print(paint(cYellow, "? ") + "Run " + paint(cBold, path) + "?  " + paint(cGray, "[y]es  [v]iew script  [N]o "))
		ans, err := a.in.ReadString('\n')
		if err != nil {
			return false
		}
		switch strings.ToLower(strings.TrimSpace(ans)) {
		case "y", "yes":
			return true
		case "v", "view":
			a.viewFile(path)
		default:
			info("Cancelled")
			return false
		}
	}
}

func (a *App) view(n *Node, act string) {
	act = strings.ToLower(act)
	path, has := n.Actions[act]
	if !has {
		fail("%s has no %s script", n.Name, act)
		return
	}
	a.viewFile(path)
}

// viewFile shows a script exactly as it would run (verified, with line numbers).
func (a *App) viewFile(path string) {
	raw, err := a.src.Read(path)
	if err != nil {
		fail("%v", err)
		return
	}
	body, perr := prepareScript(raw)
	if perr != nil {
		warn("This script will be refused: %v", perr)
		body = raw
	}
	var b strings.Builder
	b.WriteString(paint(cBold, path) + paint(cGray, fmt.Sprintf("  ·  %d bytes  ·  sha256 %s  ·  %s", len(raw), sha(raw)[:16], stripTrust(a.trust))) + "\n\n")
	for i, l := range strings.Split(strings.TrimRight(string(body), "\n"), "\n") {
		b.WriteString(paint(cGray, fmt.Sprintf("%4d  ", i+1)) + l + "\n")
	}
	if pager, err := exec.LookPath("less"); err == nil && stdinIsTerminal() {
		cmd := exec.Command(pager, "-R", "-F", "-X")
		cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(b.String()), os.Stdout, os.Stderr
		if cmd.Run() == nil {
			return
		}
	}
	fmt.Print(b.String())
}

func stripTrust(t trustState) string {
	switch t {
	case trustSigned:
		return "signed"
	case trustHashes:
		return "hash checked"
	}
	return "unsigned"
}

// lock stops two installs or updates from running at the same time on one server.
func (a *App) lock(what string) (func(), error) {
	p := filepath.Join(a.home, "run.lock")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return func() {}, nil
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		busy, _ := os.ReadFile(p)
		f.Close()
		return nil, fmt.Errorf("another adionodes is already running: %s", strings.TrimSpace(string(busy)))
	}
	_ = f.Truncate(0)
	_, _ = f.WriteAt([]byte(fmt.Sprintf("%s (pid %d, since %s)\n", what, os.Getpid(), time.Now().Format("15:04:05"))), 0)
	return func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
}

// my shows which nodes are installed on this server, by their docker containers.
func (a *App) my() {
	if _, err := exec.LookPath("docker"); err != nil {
		warn("Docker is not installed, so no container-based nodes are running here")
		return
	}
	section("Nodes on this server")
	var rows [][]string
	for _, n := range a.cat.Nodes {
		if len(n.Containers) == 0 {
			continue
		}
		state, since, found := "not installed", "", ""
		for _, c := range n.Containers {
			out, err := exec.Command("docker", "inspect", "-f", "{{.State.Status}}|{{.State.StartedAt}}", c).Output()
			if err != nil {
				continue
			}
			parts := strings.SplitN(strings.TrimSpace(string(out)), "|", 2)
			found, state = c, parts[0]
			if len(parts) == 2 {
				if t, err := time.Parse(time.RFC3339Nano, parts[1]); err == nil && state == "running" {
					since = fmtUptime(time.Since(t))
				}
			}
			if state == "running" {
				break
			}
		}
		rows = append(rows, []string{strings.ToLower(n.Name), dash(found), state, dash(since)})
	}
	if len(rows) == 0 {
		info("No node lists its containers in info.json")
		return
	}
	table([]string{"NODE", "CONTAINER", "STATE", "UP"}, rows, map[int]func(string) string{
		0: func(s string) string { return paint(cBold+cCyan, s) },
		2: func(s string) string {
			switch strings.TrimSpace(s) {
			case "running":
				return paint(cGreen, s)
			case "not installed":
				return paint(cGray, s)
			}
			return paint(cYellow, s)
		},
	})
	fmt.Println()
}

// confirm reads one answer. With no expected words, "y" and "yes" confirm.
func (a *App) confirm(question string, expect ...string) bool {
	fmt.Print(paint(cYellow, "? ") + question)
	ans, err := a.in.ReadString('\n')
	if err != nil {
		return false
	}
	ans = strings.ToLower(strings.TrimSpace(ans))
	if len(expect) == 0 {
		expect = []string{"y", "yes"}
	}
	for _, e := range expect {
		if ans == e {
			return true
		}
	}
	return false
}

func (a *App) hardware() {
	s := readSysInfo()
	a.sys = s
	section("This server")
	rows := [][]string{
		{"Hostname", s.Hostname},
		{"OS", s.OS},
		{"Kernel", dash(s.Kernel)},
		{"CPU", fmt.Sprintf("%d cores  %s", s.Cores, s.CPUModel)},
		{"RAM", fmt.Sprintf("%.1f GB total, %.1f GB available", s.RAMTotalGB, s.RAMFreeGB)},
		{"Disk /", fmt.Sprintf("%.0f GB total, %.0f GB free", s.DiskTotalGB, s.DiskFreeGB)},
		{"Uptime", fmtUptime(s.Uptime)},
	}
	table([]string{"", ""}, rows, map[int]func(string) string{0: func(x string) string { return paint(cGray, x) }})
	fmt.Println()
}

func (a *App) system(args []string) {
	if a.cat == nil || len(a.cat.System) == 0 {
		warn("No system commands loaded (system-commands.json)")
		return
	}
	if len(args) > 0 {
		for _, c := range a.cat.System {
			if strings.EqualFold(c.Name, args[0]) {
				if err := a.runShell(c.Command); err != nil {
					fail("%v", err)
				}
				return
			}
		}
		fail("Unknown system command %q", args[0])
	}
	section("System diagnostics")
	var rows [][]string
	for _, c := range a.cat.System {
		rows = append(rows, []string{c.Name, c.Description})
	}
	table([]string{"NAME", "WHAT IT SHOWS"}, rows, map[int]func(string) string{0: func(s string) string { return paint(cBold+cCyan, s) }})
	fmt.Println()
	info("Run one: %s", paint(cBold, "system ports"))
	fmt.Println()
}

func (a *App) other(args []string) {
	if a.cat == nil || len(a.cat.Other) == 0 {
		warn("No utility scripts loaded (Other/info.json)")
		return
	}
	if len(args) > 0 {
		for _, s := range a.cat.Other {
			if strings.EqualFold(s.Name, args[0]) {
				if strings.Contains(strings.ToLower(s.Name), "uninstall") && !a.confirm("This removes software from the server. Continue? [y/N] ") {
					info("Cancelled")
					return
				}
				if err := a.runScript(s.File); err != nil {
					fail("%v", err)
				}
				return
			}
		}
		fail("Unknown tool %q", args[0])
	}
	section("Utility scripts")
	var rows [][]string
	for _, s := range a.cat.Other {
		rows = append(rows, []string{s.Name, s.Description})
	}
	table([]string{"NAME", "WHAT IT DOES"}, rows, map[int]func(string) string{0: func(s string) string { return paint(cBold+cCyan, s) }})
	fmt.Println()
	info("Run one: %s", paint(cBold, "other docker-install"))
	fmt.Println()
}

func (a *App) about() {
	section("About")
	home, _ := os.UserHomeDir()
	rows := [][]string{
		{"Console", "adionodes v" + version},
		{"Scripts", a.src.Describe()},
		{"Signature", stripTrust(a.trust)},
		{"Logs", filepath.Join(home, ".adionodes", "logs")},
		{"Website", "https://airdrops.io"},
	}
	table([]string{"", ""}, rows, map[int]func(string) string{0: func(x string) string { return paint(cGray, x) }})
	fmt.Println()
}
