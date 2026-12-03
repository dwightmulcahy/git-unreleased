package main

import (
 "os"
 "syscall"
 "testing"
 "unsafe"
)

func TestTerminalWidth(t *testing.T) {
 env:=func(v string)func(string)string{return func(string)string{return v}}
 f,err:=os.CreateTemp(t.TempDir(),"output")
 if err!=nil{t.Fatal(err)}
 defer f.Close()
 if got:=terminalWidth(env("132"),f);got!=132{t.Fatalf("COLUMNS width=%d",got)}
 for _,v:=range []string{"","0","-5","wide"}{
  if got:=terminalWidth(env(v),f);got!=0{t.Fatalf("COLUMNS=%q on regular file width=%d",v,got)}
 }
 pty,err:=os.OpenFile("/dev/ptmx",os.O_RDWR,0)
 if err!=nil{t.Skip("no pseudo-terminal:",err)}
 defer pty.Close()
 ws:=struct{Row,Col,X,Y uint16}{Row:24,Col:77}
 if _,_,e:=syscall.Syscall(syscall.SYS_IOCTL,pty.Fd(),uintptr(syscall.TIOCSWINSZ),uintptr(unsafe.Pointer(&ws)));e!=0{t.Skip("cannot size pseudo-terminal:",e)}
 if got:=terminalWidth(env(""),pty);got!=77{t.Fatalf("pty width=%d",got)}
}
