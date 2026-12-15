package main

import (
    "fmt"
    "os"
    flag "github.com/spf13/pflag"
)

func main() {
    fs := flag.NewFlagSet("root", flag.ExitOnError)
    fs.Usage = func() {
        fmt.Printf("Usage: %s [flags] <command> [<args>]\n", os.Args[0])
        fmt.Println("\nSubcommands:")
        fmt.Println("  create    Create a devcontainer schema.")
        fmt.Println("  up        Start running the devcontainer.")
        fmt.Println("  feature   Add features to the devcontainer schema.")
        fmt.Println("\nFlags:")
        fs.PrintDefaults()
    }
    fs.BoolP("help", "h", false, "Show this help message.")

    if len(os.Args) < 2 { fs.Usage(); os.Exit(1) }

    cargs := os.Args[2:]
    switch cmd := os.Args[1]; cmd {
    case "create":
        create(cargs)
    case "up":
        up(cargs)
    case "feature":
        feature(cargs)
    default:
        fs.Usage(); os.Exit(1)
    }
}
