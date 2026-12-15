package main

import (
    "log"
    "fmt"
    "os"
    "os/exec"
    flag "github.com/spf13/pflag"
)

func up(args []string) {
    fs := flag.NewFlagSet("up", flag.ExitOnError)
    fs.Usage = func() {
        fmt.Printf("Usage: %s up [flags] <path>\n", os.Args[0])
        fmt.Println("\nArguments:")
        fmt.Println("  path   Path for the .devcontainer/ directory (required).")
        fmt.Println("\nFlags:")
        fs.PrintDefaults()
    }
    help := fs.BoolP("help", "h", false, "Show this help message.")

    err := fs.Parse(args)
    if err != nil { log.Fatal("Could not parse flags.") }

    if len(args) < 1 { fs.Usage(); os.Exit(1) }
    if *help { fs.Usage(); os.Exit(0) }

    cmd := exec.Command("devcontainer", "up", "--workspaceFolder", args[0])
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr

    if err := cmd.Run(); err != nil { log.Printf("%#v", err) }
}
