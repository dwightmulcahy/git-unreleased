package main

import (
 "context"
 "os"
 "os/signal"
 "syscall"
 "time"

 "github.com/dwightmulcahy/git-unreleased/internal/cli"
 "github.com/dwightmulcahy/git-unreleased/internal/github"
)

var version = "dev"

func terminal(f *os.File) bool {
 info,err:=f.Stat()
 return err==nil && info.Mode()&os.ModeCharDevice!=0
}

var exitProcess = os.Exit

func main(){
 ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM)
 code:=cli.Run(ctx,os.Args[1:],version,github.New(),os.Stdout,os.Stderr,cli.Environment{
  StdoutTTY:terminal(os.Stdout),StderrTTY:terminal(os.Stderr),
  NoColor:os.Getenv("NO_COLOR")!="",DumbTerminal:os.Getenv("TERM")=="dumb",Now:time.Now,
 })
 cancel()
 exitProcess(code)
}
