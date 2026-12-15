package main

import (
    "encoding/json"
    "log"
    "os"
)


func feature(args []string) {
    fs := flag.NewFlagSet("feature", flag.ExitOnError)
    fs.Usage = func() {
        fmt.Printf("Usage: %s feature [flags] <command> [<args>]\n\n", os.Args[0])
        fmt.Println("Subcommands:")
        fmt.Println("  add   Add a feature to the devcontainer.")
        fmt.Println("  rm    Remove a feature from the devcontainer.")
        fmt.Println("\nFlags:")
        fs.PrintDefaults()
    }
    help := fs.BoolP("help", "h", false, "Show this help message.")
    if len(os.Args) < 1 { fs.Usage(); os.Exit(1) }
    if *help { fs.Usage(); os.Exit(0) }

    cargs := args[1:]
    switch cmd := args[0]; cmd {
    case "add":
        add(cargs)
    case "rm", "remove":
        rm(cargs)
    default:
        fs.Usage(); os.Exit(1)
    }
}

func add(args []string) {
    fs := flag.NewFlagSet("feature_add", flag.ExitOnError)
    fs.Usage = func() {
        fmt.Printf("Usage: %s feature add [flags] <feature> <path>\n\n", os.Args[0])
        fmt.Println("Arguments:")
        fmt.Println("  feature   Feature link or shorthand (required).")
        fmt.Println("  path      Path of the .devcontainer/ directory (required).")
        fmt.Println("\nFlags:")
        fs.PrintDefaults()
    }
    help := fs.BoolP("help", "h", false, "Show this help message.")
    if len(args) < 2 {{ fs.Usage(); os.Exit(1) }}
    if *help { fs.Usage(); os.Exit(0) }

    var feature string = args[0]
    var dc_path string = args[1]

    data, err := os.ReadFile(dc_path + "/.devcontainer/devcontainer.json")
    if err != nil { log.Fatal("Could not read devcontainer.json.") }

    var dcj map[string]any
    err = json.Unmarshal(data, &dcj)
    if err != nil { log.Fatal("The devcontainer.json is invalid.") }

    features, ok := dcj["features"].(map[string]any)
    if !ok { features = map[string]any{} }

    features[feature] = map[string]any{}
    dcj["features"] = features
    data, err = json.MarshalIndent(&dcj, "", "   ")
    if err != nil { log.Fatal("Devcon could not reformat into json.") }

    err = os.WriteFile(dc_path + "/.devcontainer/devcontainer.json", data, 0644)
    if err != nil { log.Fatal("Error writing to file.") }
}

func rm(args []string) {
    fs := flag.NewFlagSet("feature_rm", flag.ExitOnError)
    fs.Usage = func() {
        fmt.Printf("Usage: %s feature rm [flags] <feature> <path>\n\n", os.Args[0])
        fmt.Println("Aliases:")
        fmt.Println("  remove")
        fmt.Println("Arguments:")
        fmt.Println("  feature   Feature link or shorthand (required).")
        fmt.Println("  path      Path of the .devcontainer/ directory (required).")
        fmt.Println("\nFlags:")
        fs.PrintDefaults()
    }
    help := fs.BoolP("help", "h", false, "Show this help message.")
    if len(args) < 2 {{ fs.Usage(); os.Exit(1) }}
    if *help { fs.Usage(); os.Exit(0) }

    var feature string = args[0]
    var dc_path string = args[1]

    data, err := os.ReadFile(dc_path + "/.devcontainer/devcontainer.json")
    if err != nil { log.Fatal("Could not read devcontainer.json.") }

    var dcj map[string]any
    err = json.Unmarshal(data, &dcj)
    if err != nil { log.Fatal("The devcontainer.json is invalid.") }

    features, ok := dcj["features"].(map[string]any)
    if !ok { log.Fatal("No features found in devcontainer.json.") }
    if _, exists := features[feature]; !exists { log.Fatal("Feature not found: " + feature) }

    delete(features, feature)
    dcj["features"] = features
    data, err = json.MarshalIndent(&dcj, "", "   ")
    if err != nil { log.Fatal("Devcon could not reformat into json.") }

    err = os.WriteFile(dc_path + "/.devcontainer/devcontainer.json", data, 0644)
    if err != nil { log.Fatal("Error writing to file.") }
}
