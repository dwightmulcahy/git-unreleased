package main

import (
 "context"
 "os"
 "os/signal"
 "strconv"
 "syscall"
 "time"
 "unsafe"

 "github.com/dwightmulcahy/git-unreleased/internal/cli"
 "github.com/dwightmulcahy/git-unreleased/internal/github"
)

var version = "dev"

func terminal(f *os.File) bool {
 info,err:=f.Stat()
 return err==nil && info.Mode()&os.ModeCharDevice!=0
}

// terminalWidth mirrors Python's shutil.get_terminal_size: a positive COLUMNS
// wins, otherwise the stdout window size is queried; 0 selects the default.
func terminalWidth(getenv func(string) string,f *os.File) int {
 if n,err:=strconv.Atoi(getenv("COLUMNS"));err==nil&&n>0{return n}
 var ws struct{Row,Col,X,Y uint16}
 if _,_,e:=syscall.Syscall(syscall.SYS_IOCTL,f.Fd(),uintptr(syscall.TIOCGWINSZ),uintptr(unsafe.Pointer(&ws)));e!=0{return 0}
 return int(ws.Col)
}

var exitProcess = os.Exit

func main(){
 ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM)
 code:=cli.Run(ctx,os.Args[1:],version,github.New(),os.Stdout,os.Stderr,cli.Environment{
  StdoutTTY:terminal(os.Stdout),StderrTTY:terminal(os.Stderr),
  NoColor:os.Getenv("NO_COLOR")!="",DumbTerminal:os.Getenv("TERM")=="dumb",Now:time.Now,
  Width:terminalWidth(os.Getenv,os.Stdout),
 })
 cancel()
 exitProcess(code)
}
