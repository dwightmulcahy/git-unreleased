package main

import (
 "os"
 "os/exec"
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

func TestMain(t *testing.T) {
 // Invoke the real entry point in a subprocess so os.Exit and signal
 // registration are exercised without terminating the parent test.
 if os.Getenv("GIT_UNRELEASED_TEST_ENTRY")=="1" {
  os.Args=[]string{"git-unreleased",os.Getenv("GIT_UNRELEASED_TEST_ARG")}
  main()
  return
 }
 for _,tc:=range []struct{arg string;code int;want string}{
  {"--version",0,version},
  {"--unknown",2,"unknown"},
 } {
  cmd:=exec.Command(os.Args[0],"-test.run=^TestMain$")
  cmd.Env=append(os.Environ(),"GIT_UNRELEASED_TEST_ENTRY=1","GIT_UNRELEASED_TEST_ARG="+tc.arg)
  out,err:=cmd.CombinedOutput()
  code:=0
  if err!=nil{
   e,ok:=err.(*exec.ExitError)
   if !ok{t.Fatal(err)}
   code=e.ExitCode()
  }
  if code!=tc.code||!strings.Contains(string(out),tc.want){t.Fatalf("%s: exit=%d output=%s",tc.arg,code,out)}
 }
}
