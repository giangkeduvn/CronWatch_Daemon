package main

import (
	"fmt"
	"os"
)

const appVersion = "0.9.2"

func main() {
	fmt.Printf("%s v%s (pid=%d)\n", "CronWatch_Daemon", appVersion, os.Getpid())
}
