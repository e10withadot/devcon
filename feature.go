package main

import (
    "encoding/json"
    "log"
    "fmt"
    "os"
    "maps"
    flag "github.com/spf13/pflag"
)

func read_dcj(path string, usage func()) map[string]any {
    data, err := os.ReadFile(path + "/.devcontainer/devcontainer.json")
    if err != nil { usage(); os.Exit(1) }

    var dcj map[string]any
    err = json.Unmarshal(data, &dcj)
    if err != nil { log.Fatal("The devcontainer.json is invalid.") }
    return dcj
}

func write_dcj(dict map[string]any, path string) {
    data, err := json.MarshalIndent(&dict, "", "   ")
    if err != nil { log.Fatal("Devcon could not reformat into json.") }

    err = os.WriteFile(path + "/.devcontainer/devcontainer.json", data, 0644)
    if err != nil { log.Fatal("Error writing to file.") }
}

func feature(args []string) {
    fs := flag.NewFlagSet("feature", flag.ExitOnError)
    fs.Usage = func() {
        fmt.Printf("Usage: %s feature [flags] <command> [<args>]\n", os.Args[0])
        fmt.Println("\nSubcommands:")
        fmt.Println("  add   Add a feature to the devcontainer.")
        fmt.Println("  rm    Remove a feature from the devcontainer.")
        fmt.Println("  ls    List the features of a devcontainer.")
        fmt.Println("\nFlags:")
        fs.PrintDefaults()
    }
    fs.BoolP("help", "h", false, "Show this help message.")

    if len(os.Args) < 1 { fs.Usage(); os.Exit(1) }
    cargs := args[1:]
    switch cmd := args[0]; cmd {
    case "add":
        add(cargs)
    case "rm", "remove":
        rm(cargs)
    case "ls", "list":
        ls(cargs)
    default:
        fs.Usage(); os.Exit(1)
    }
}

func add(args []string) {
    fs := flag.NewFlagSet("feature_add", flag.ExitOnError)
    fs.Usage = func() {
        fmt.Printf("Usage: %s feature add [flags] <feature> <path>\n", os.Args[0])
        fmt.Println("\nArguments:")
        fmt.Println("  feature   Feature link or shorthand (required).")
        fmt.Println("  path      Path of the .devcontainer/ directory (required).")
        fmt.Println("\nFlags:")
        fs.PrintDefaults()
    }
    help := fs.BoolP("help", "h", false, "Show this help message.")

    err := fs.Parse(args)
    if err != nil { log.Fatal("Could not parse flags.") }

    if *help { fs.Usage(); os.Exit(0) }
    if len(args) < 2 {{ fs.Usage(); os.Exit(1) }}

    var feature string = args[0]
    var dc_path string = args[1]

    dcj := read_dcj(dc_path, fs.Usage)
    features, ok := dcj["features"].(map[string]any)
    if !ok { features = map[string]any{} }

    features[feature] = map[string]any{}
    dcj["features"] = features
    write_dcj(dcj, dc_path)
}

func rm(args []string) {
    fs := flag.NewFlagSet("feature_rm", flag.ExitOnError)
    fs.Usage = func() {
        fmt.Printf("Usage: %s feature rm [flags] <feature> <path>\n", os.Args[0])
        fmt.Println("\nAliases:")
        fmt.Println("  remove")
        fmt.Println("\nArguments:")
        fmt.Println("  feature   Feature link or shorthand (required).")
        fmt.Println("  path      Path of the .devcontainer/ directory (required).")
        fmt.Println("\nFlags:")
        fs.PrintDefaults()
    }
    help := fs.BoolP("help", "h", false, "Show this help message.")

    err := fs.Parse(args)
    if err != nil { log.Fatal("Could not parse flags.") }

    if *help { fs.Usage(); os.Exit(0) }
    if len(args) < 2 {{ fs.Usage(); os.Exit(1) }}

    var feature string = args[0]
    var dc_path string = args[1]

    dcj := read_dcj(dc_path, fs.Usage)
    features, ok := dcj["features"].(map[string]any)
    if !ok { log.Fatal("No features found in devcontainer.json.") }
    if _, exists := features[feature]; !exists { log.Fatal("Feature not found: " + feature) }

    delete(features, feature)
    dcj["features"] = features
    write_dcj(dcj, dc_path)
}

func ls(args []string) {
    fs := flag.NewFlagSet("feature_ls", flag.ExitOnError)
    fs.Usage = func() {
        fmt.Printf("Usage: %s feature ls [flags] <path>\n", os.Args[0])
        fmt.Println("\nAliases:")
        fmt.Println("  list")
        fmt.Println("\nArguments:")
        fmt.Println("  path      Path of the .devcontainer/ directory (required).")
        fmt.Println("\nFlags:")
        fs.PrintDefaults()
    }
    help := fs.BoolP("help", "h", false, "Show this help message.")

    err := fs.Parse(args)
    if err != nil { log.Fatal("Could not parse flags.") }

    if *help { fs.Usage(); os.Exit(0) }
    if len(args) < 1 { fs.Usage(); os.Exit(1) }

    var dc_path string = args[0]

    dcj := read_dcj(dc_path, fs.Usage)

    features, ok := dcj["features"].(map[string]any)
    if !ok { features = map[string]any{} }

    for k := range maps.Keys(features) { fmt.Println(k) }
}
