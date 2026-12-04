package cli

import (
 "errors"
 "io"
 "testing"
 "github.com/dwightmulcahy/git-unreleased/internal/github"
)

func TestCommitFilters(t *testing.T){
 rows:=[]github.ScanResult{
 {Classification:map[string]int{"breaking":1,"fix":1}},
 {Classification:map[string]int{"feature":1}},
 {Classification:map[string]int{"dependency":1}},
 {Classification:map[string]int{"docs":1,"fix":0}},
 {},
 {Status:"ERROR"},
 {PRError:errors.New("offline")},
 }
 for _,tc:=range []struct{args []string;want int}{
 {nil,7},
 {[]string{"--min-bump","major"},3},
 {[]string{"--min-bump","minor"},4},
 {[]string{"--min-bump","patch"},5},
 {[]string{"--min-bump","review"},6},
 {[]string{"--type","fix, docs","--type","dependency"},5},
 {[]string{"--min-bump","minor","--type","docs"},2},
 }{
 o,err:=Parse(tc.args,io.Discard)
 if err!=nil{t.Fatal(err)}
 if got:=len(o.FilterCommits(rows));got!=tc.want{t.Fatal(tc.args,got,tc.want)}
 }
 for _,args:=range [][]string{{"--min-bump","bad"},{"--type","bad"},{"--type","fix,"}}{
 if _,err:=Parse(args,io.Discard);err==nil{t.Fatal(args)}
 }
}
