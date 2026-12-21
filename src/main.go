package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

const version = "0.2.1"

var revision = "dev"

const usage = `spor - local engineering workflow
  spor --version | --help | doctor
  spor scaffold DIR [--profile go] [--module PATH] [--dry-run]
  spor bootstrap DIR --profile NAME [--decisions FILE] [--check-script FILE] [--automation] [--dry-run] | verify [DIR]
  spor install|uninstall --scope project [--dry-run] | update [DIR] [--dry-run]
  spor standards discover [--dry-run] | check --offline | refresh --dry-run | show --why ID
  spor standards show|diff|apply|history|revert project|global [options]
  spor skills list|show|explain|diff|apply|history|revert|validate|test [options] | skills --help
  spor context --action NAME [--tag TERM]... --path PATH [--explain] [--show-excluded] [--budget N]
  spor context --help lists actions`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "spor:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Println(usage)
		return nil
	}
	switch args[0] {
	case "skills":
		return skillsCommand(args[1:])
	case "scaffold":
		return scaffold(args[1:])
	case "bootstrap":
		return bootstrap(args[1:])
	case "verify":
		if len(args) == 1 {
			return verify(".")
		}
		if len(args) == 2 {
			return verify(args[1])
		}
	case "install", "uninstall", "update":
		return projectCommand(args[0], args[1:])
	}
	if args[0] == "context" {
		return contextCommand(args[1:])
	}
	if args[0] == "standards" {
		return standards(args[1:])
	}
	if len(args) == 1 {
		switch args[0] {
		case "--version":
			fmt.Println("spor", version, revision)
			return nil
		case "--help":
			fmt.Println(usage)
			return nil
		case "doctor":
			path, err := os.Executable()
			if err != nil {
				return err
			}
			fmt.Println(path, version, revision, runtime.Version())
			for _, tool := range []string{"git", "go", "gofmt", "sh"} {
				p, e := exec.LookPath(tool)
				if e != nil {
					return e
				}
				fmt.Println(tool, p)
			}
			return nil
		}
	}
	return fmt.Errorf("invalid arguments\n%s", usage)
}
