package main

import (
    "log"
    "os"
    "os/exec"
)

func up(args []string) {
    if len(args) < 1 {
        log.Fatal("Path required.")
    }
    cmd := exec.Command("devcontainer", "up", "--workspaceFolder", args[0])
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    if err := cmd.Run(); err != nil {
        log.Printf("%#v", err)
    }
}
