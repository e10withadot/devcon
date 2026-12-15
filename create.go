package main

import (
    "encoding/json"
    "log"
    "net/http"
    "os"
    "fmt"
    "strings"
    flag "github.com/spf13/pflag"
    huh "charm.land/huh/v2"
)

func create(args []string) {
    fs := flag.NewFlagSet("create", flag.ExitOnError)

    fs.Usage = func() {
        fmt.Printf("Usage: %s create [flags] <path>\n", os.Args[0])
        fmt.Println("\nArguments:")
        fmt.Println("  path   Path for the .devcontainer/ directory (required).")
        fmt.Println("\nFlags:")
        fs.PrintDefaults()
    }

    repo    := fs.StringP("image",      "i", "",    "Devcontainer image to use.")
    version := fs.StringP("version",    "v", "",    "Devcontainer version to use. Overrides latest flag.")
    help    :=   fs.BoolP("help",       "h", false, "Show this help message.")
    latest  :=   fs.BoolP("latest",     "l", false, "Use latest version.")
    docker  :=   fs.BoolP("dockerfile", "d", false, "Create Dockerfile for devcontainer.")
    compose :=   fs.BoolP("compose",    "c", false, "Create Docker Compose YAML for devcontainer.")

    if err := fs.Parse(args); err != nil { log.Fatal("Could not parse flags.") }
    if *help { fs.Usage(); os.Exit(0) }

    args = fs.Args()
    if len(args) < 1 { fs.Usage(); os.Exit(1) }
    pwd := args[0] + "/.devcontainer"

    def_repo := "mcr.microsoft.com/devcontainers/"

    var form *huh.Form
    if *repo == "" {
        urls := get_container_urls("https://api.github.com/repos/devcontainers/images/git/trees/HEAD?recursive=1", def_repo)
        if len(urls) == 0 { log.Fatal("No devcontainers found.") }
        form = huh.NewForm(
            huh.NewGroup(
                huh.NewSelect[string]().
                Title("Which base devcontainer?").
                Options(urls...).
                Value(repo),
            ),
        )
        if err := (*form).Run(); err != nil { log.Fatalf("%#v", err) }
    }

    if *version == "" {
        repo_name := strings.TrimPrefix(*repo, def_repo)
        tag_opts := get_container_tags(repo_name, "https://mcr.microsoft.com/v2/devcontainers/")
        if tag_opts == nil { log.Fatalf("No versions found for %s.", repo_name) }

        if !*latest {
            form = huh.NewForm(
                huh.NewGroup(
                    huh.NewConfirm().
                    Title("Use the latest version?").
                    Affirmative("Yes").
                    Negative("No").
                    Value(latest),
                ),
            )
            if err := (*form).Run(); err != nil { log.Fatalf("%#v", err) }
        }

        if *latest { *version = "latest" } else {
            form = huh.NewForm(
                huh.NewGroup(
                    huh.NewSelect[string]().
                    Title("Which version?").
                    Options(tag_opts...).
                    Value(version),
                ),
            )
            if err := (*form).Run(); err != nil { log.Fatalf("%#v", err) }
        }
    }

    if err := os.Mkdir(pwd, 0750); err != nil && !os.IsExist(err) { log.Fatalf("%#v", err) }

    dc_json := map[string]any{}
    repo_ref := *repo
    if !strings.Contains(repo_ref, "/") {
        repo_ref = def_repo + repo_ref
    }
    image := repo_ref + ":" + *version
    if *compose {
        if *docker {
            os.WriteFile(pwd + "/compose.yml", []byte("services:\n  main:\n    build:\n      context: ..\n      dockerfile: .devcontainer/Dockerfile\n    command: sleep infinity\n"), 0666)
            os.WriteFile(pwd + "/Dockerfile", []byte("FROM " + image + "\n"), 0666)
        } else {
            os.WriteFile(pwd + "/compose.yml", []byte("services:\n  main:\n    image: " + image + "\n    command: sleep infinity\n"), 0666)
        }
        dc_json["dockerComposeFile"] = "compose.yml"
        dc_json["service"] = "main"
    } else if !*compose && *docker {
        os.WriteFile(pwd + "/Dockerfile", []byte("FROM " + image + "\n"), 0666)
        dc_json["build"] = map[string]any{ "dockerfile": "Dockerfile", "context": ".." }
    } else {
        dc_json["image"] = image
    }
    var data []byte; var err error
    if data, err = json.MarshalIndent(&dc_json, "", "   "); err != nil {
        log.Fatal("Devcon could not reformat into json. Please report this error.")
    }
    os.WriteFile(pwd + "/devcontainer.json", data, 0666)
}

func get_container_urls(repo string, image_repo string) []huh.Option[string] {
    request, err := http.NewRequest("GET", repo, nil)
    if err != nil { log.Fatalf("%#v", err) }
    client := &http.Client{}
    response, err := client.Do(request)
    if err != nil { log.Fatalf("%#v", err) }
    defer response.Body.Close()

    var dc_dict struct {
        Tree []struct {
            Path string `json:"path"`
            Mode string `json:"mode"`
        } `json:"tree"`
    }
    if err = json.NewDecoder(response.Body).Decode(&dc_dict); err != nil { log.Fatalf("%#v", err) }
    urls := make([]huh.Option[string], 0)
    for _, item := range dc_dict.Tree {
        if strings.HasPrefix(item.Path, "src/") && item.Mode == "040000" {
            var name string
            if name = strings.TrimPrefix(item.Path, "src/"); !strings.Contains(name, "/") {
                urls = append(urls, huh.NewOption(
                    name,
                    image_repo + name,
                ))
            }
        }
    }
    return urls
}

func get_container_tags(image string, repo string) []huh.Option[string] {
    request, err := http.NewRequest("GET", repo + image + "/tags/list", nil)
    if err != nil { log.Fatalf("%#v", err) }
    client := &http.Client{}
    response, err := client.Do(request)
    if err != nil { log.Fatalf("%#v", err) }
    defer response.Body.Close()

    var tag_dict struct {
        Tags []string `json:"tags"`
    }
    if err = json.NewDecoder(response.Body).Decode(&tag_dict); err != nil { log.Fatalf("%#v", err) }
    if len(tag_dict.Tags) == 0 { log.Fatalf("No versions found for %s.", image) }
    tag_opts := make([]huh.Option[string], 0)
    for _, tag := range tag_dict.Tags {
        tag_opts = append(tag_opts, huh.NewOption(tag, tag))
    }
    return tag_opts
}
