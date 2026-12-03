package cli

import (
 "bytes"
 "context"
 "errors"
 "strings"
 "testing"
 "time"

 "github.com/dwightmulcahy/git-unreleased/internal/github"
)

type fakeBackend struct {
 err error
 results []github.ScanResult
}
func (f fakeBackend) Repositories(context.Context,string)([]github.Repository,error){
 return []github.Repository{{Name:"alpha"}},f.err
}
func (f fakeBackend) Scan(_ context.Context,_ []github.Repository,_ int,_ time.Time,progress func(github.ScanResult))[]github.ScanResult{
 for _,r:=range f.results{progress(r)}
 return f.results
}
type brokenWriter struct{}
func (brokenWriter) Write([]byte)(int,error){return 0,errors.New("write failed")}

func TestRun(t *testing.T){
 now:=func()time.Time{return time.Unix(0,0)}
 good:=fakeBackend{results:[]github.ScanResult{{Repository:github.Repository{Name:"alpha"},Ahead:1,Status:"AHEAD"},{Status:"IDENTICAL"}}}
 bad:=fakeBackend{results:[]github.ScanResult{{Status:"ERROR",Error:errors.New("scan failed")}}}
 for _,tc:=range []struct{args []string;b fakeBackend;env Environment;code int;out,err string}{
 {[]string{"--help"},good,Environment{},0,"","Usage"},
 {[]string{"--invalid"},good,Environment{},2,"","flag provided"},
 {[]string{"--version"},good,Environment{},0,"git-unreleased v1.0.0",""},
 {nil,fakeBackend{err:errors.New("offline")},Environment{},1,"","offline"},
 {[]string{"--repo","missing"},good,Environment{},1,"","missing"},
 {[]string{"--json"},good,Environment{},0,"\"repositories\"","1 pending releases"},
 {nil,good,Environment{StdoutTTY:true,StderrTTY:true},0,"alpha","[1/1]"},
 {[]string{"--no-progress","--no-color"},good,Environment{StderrTTY:true},0,"alpha","Checked"},
 {nil,bad,Environment{},1,"","Checked"},
 }{
  var out,err bytes.Buffer
  tc.env.Now=now
  code:=Run(context.Background(),tc.args,"v1.0.0",tc.b,&out,&err,tc.env)
  if code!=tc.code||!strings.Contains(out.String(),tc.out)||!strings.Contains(err.String(),tc.err){t.Fatalf("%v: %d %q %q",tc.args,code,out.String(),err.String())}
 }
 for _,args:=range [][]string{nil,{"--json"}}{
  var err bytes.Buffer
  if Run(context.Background(),args,"dev",good,brokenWriter{},&err,Environment{Now:now})!=1||!strings.Contains(err.String(),"write failed"){t.Fatal(err.String())}
 }
}
