package gitugo

import (
	"bufio"
	"fmt"
	"github.com/pkg/browser"
	"log"
	"os"
	"os/exec"
)

func OpenUrl(url string) {
	// silence browser logs
	browser.Stdout = nil
	browser.Stderr = nil
	err := browser.OpenURL(url)
	if err != nil {
		fmt.Println(err)
		return
	}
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
