package main

import (
    "log"
    "os"
)

func main() {
    if len(os.Args) < 2 {
        log.Fatal("Subcommand required.")
    }
    cargs := os.Args[2:]
    switch cmd := os.Args[1]; cmd {
    case "create":
        create(cargs)
    case "up":
        up(cargs)
    case "feature":
        feature(cargs)
    default:
        log.Fatal("Invalid command:", cmd)
    }
}
