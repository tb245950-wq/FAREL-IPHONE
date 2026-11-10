package main

import (
    "log"
    "os"
    "os/signal"
    "syscall"
)

func main() {
    log.Println("VulnSight Worker started")

    signals := make(chan os.Signal, 1)
    signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

    <-signals

    log.Println("VulnSight Worker shutting down")
}
