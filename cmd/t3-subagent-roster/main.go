package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/catalog"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/config"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/injector"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/mcp"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/router"
	"github.com/Parumezatizu/t3code-subagent-roster/internal/server"
	"log"
	"os"
	"path/filepath"
	"strconv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: t3-subagent-roster serve|mcp|resolve|apply|uninstall")
	}
	home := os.Getenv("T3CODE_HOME")
	if home == "" {
		user, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		home = filepath.Join(user, ".t3")
	}
	dir := filepath.Join(home, "subagent-roster")
	path := filepath.Join(dir, "config.json")
	cmd := os.Args[1]
	switch cmd {
	case "mcp":
		return mcp.ServeStdio(home, path)
	case "uninstall":
		_, err := injector.RemoveAll(home)
		return err
	case "serve", "apply", "resolve":
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
	store, err := config.NewStore(path)
	if err != nil {
		return err
	}
	if cmd == "resolve" {
		f := flag.NewFlagSet(cmd, flag.ContinueOnError)
		var req router.ResolveRequest
		f.StringVar(&req.Role, "role", "worker", "role ID")
		f.StringVar(&req.Complexity, "complexity", "standard", "light, standard, heavy")
		f.StringVar(&req.ParentProvider, "parent-provider", "", "parent provider")
		f.StringVar(&req.ParentModel, "parent-model", "", "parent model")
		if err := f.Parse(os.Args[2:]); err != nil {
			return err
		}
		if router.Complexity(req.Complexity) != req.Complexity {
			return fmt.Errorf("invalid complexity")
		}
		snap, err := catalog.Load(home)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(router.Resolve(store.Get(), snap, req))
	}
	host := os.Getenv("T3_ROSTER_BIND_HOST")
	if host == "" {
		host = "0.0.0.0"
	}
	port := 18794
	if p := os.Getenv("T3_ROSTER_BIND_PORT"); p != "" {
		port, err = strconv.Atoi(p)
		if err != nil || port < 1 || port > 65535 {
			return fmt.Errorf("invalid T3_ROSTER_BIND_PORT")
		}
	}
	s := server.New(home, dir, host, port, store, nil)
	if cmd == "apply" {
		return s.SyncClients(true)
	}
	return s.ListenAndServe()
}
