package main

import (
 "os"
 "strings"
 "testing"
)

func TestTerminal(t *testing.T) {
 f,err:=os.CreateTemp(t.TempDir(),"output")
 if err!=nil{t.Fatal(err)}
 if terminal(f){t.Fatal("regular file detected as terminal")}
 if err:=f.Close();err!=nil{t.Fatal(err)}
 if terminal(f){t.Fatal("closed file detected as terminal")}
}

func TestEntryPoint(t *testing.T) {
 oldArgs,oldExit,oldOut,oldErr:=os.Args,exitProcess,os.Stdout,os.Stderr
 defer func(){os.Args,exitProcess,os.Stdout,os.Stderr=oldArgs,oldExit,oldOut,oldErr}()
 for _,tc:=range []struct{arg string;code int;want string}{
  {"--version",0,version},
  {"--unknown",2,"unknown"},
 } {
  f,err:=os.CreateTemp(t.TempDir(),"output")
  if err!=nil{t.Fatal(err)}
  os.Stdout,os.Stderr=f,f
  os.Args=[]string{"git-unreleased",tc.arg}
  code:=-1
  exitProcess=func(n int){code=n}
  main()
  if err:=f.Close();err!=nil{t.Fatal(err)}
  out,err:=os.ReadFile(f.Name())
  if err!=nil{t.Fatal(err)}
  if code!=tc.code||!strings.Contains(string(out),tc.want){t.Fatalf("%s: exit=%d output=%s",tc.arg,code,out)}
 }
}
