package gitugo

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/pkg/browser"
)

func OpenUrl(url string) {
	// silence browser logs
	browser.Stdout = nil
	browser.Stderr = nil
	if err := browser.OpenURL(url); err == nil {
		return
	}
	// xdg-open gives up when it cannot detect a desktop environment (e.g.
	// wayland session driven from tty/tmux/ssh), so fall back to the xdg
	// desktop portal (on Plasma: xdg-desktop-portal-kde) - the wayland
	// native equivalent which opens the url in the graphical session
	if openViaPortal(url) {
		return
	}
	fmt.Printf("cannot open %s in a browser\n", url)
}

// openViaPortal calls org.freedesktop.portal.OpenURI.OpenURI on the session
// bus; the portal service then opens the url with the configured default app
func openViaPortal(url string) bool {
	gdbus := []string{"gdbus", "call", "--session",
		"--dest", "org.freedesktop.portal.Desktop",
		"--object-path", "/org/freedesktop/portal/desktop",
		"--method", "org.freedesktop.portal.OpenURI.OpenURI",
		"", url, "{}"}
	busctl := []string{"busctl", "--user", "call",
		"org.freedesktop.portal.Desktop",
		"/org/freedesktop/portal/desktop",
		"org.freedesktop.portal.OpenURI", "OpenURI",
		"sas{sv}", "", "1", url, "0"}
	for _, args := range [][]string{gdbus, busctl} {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Env = sessionBusEnvironment()
		if err := cmd.Run(); err == nil {
			return true
		}
	}
	return false
}

// sessionBusEnvironment lets callers from shells without a session bus
// address (ssh, fresh tty) still reach the portal of the active session
func sessionBusEnvironment() []string {
	env := os.Environ()
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		bus := filepath.Join("/run/user", strconv.Itoa(os.Getuid()), "bus")
		if _, err := os.Stat(bus); err == nil {
			env = append(env, "DBUS_SESSION_BUS_ADDRESS=unix:path="+bus)
		}
	}
	return env
}

func RunCmd(command string) {
	cmd := exec.Command("bash", "-c", command)
	fmt.Println(command)
	stderr, err := cmd.StderrPipe() // FIXME - only prints stderr
	if err != nil {
		log.Fatal(err)
	}
	err = cmd.Start()
	if err != nil {
		log.Fatal(err)
	}
	buf := bufio.NewReader(stderr) // Notice that this is not in a loop
	num := 1
	for {
		line, _, err := buf.ReadLine()
		if err != nil {
			os.Exit(0)
		}
		num += 1
		fmt.Println(string(line))
	}
}
