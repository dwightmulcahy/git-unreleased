package cli

import (
 "bytes"
 "context"
 "strings"
 "testing"
 "time"

 "github.com/dwightmulcahy/git-unreleased/internal/github"
)

func TestProgressLine(t *testing.T) {
 for _,tc:=range []struct{done,total,frame,width int;want string}{
 {0,2,0,100,"ETA: --"},
 {1,2,1,100,"50.0% [1/2] Pending: 1 | ETA: 2.0s"},
 {0,0,2,0,"100.0%"},
 {2,1,3,100,"200.0%"},
 {1,2,0,2,"|"},
 }{
 got:=progressLine(tc.done,tc.total,1,tc.frame,"alpha",2*time.Second,tc.width)
 if !strings.Contains(got,tc.want){t.Fatalf("%q missing %q",got,tc.want)}
 }
}

type slowBackend struct{fakeBackend}
func (f slowBackend) Scan(_ context.Context,_ []github.Repository,_ int,_ time.Time,progress func(github.ScanResult))[]github.ScanResult{
 time.Sleep(250*time.Millisecond)
 return f.fakeBackend.Scan(context.Background(),nil,0,time.Time{},progress)
}

func TestPeriodicProgress(t *testing.T){
 var out,err bytes.Buffer
 code:=Run(context.Background(),nil,"dev",slowBackend{fakeBackend{}},&out,&err,Environment{StderrTTY:true,Now:time.Now})
 if code!=0||!strings.Contains(err.String(),"/ ░"){t.Fatalf("%d %q",code,err.String())}
}
