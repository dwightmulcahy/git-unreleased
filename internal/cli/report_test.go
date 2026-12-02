package cli

import (
 "bytes"
 "encoding/json"
 "errors"
 "testing"
 "github.com/dwightmulcahy/git-unreleased/internal/github"
)

func TestReport(t *testing.T){
 n,age:=1,5
 rows:=[]github.ScanResult{
  {Repository:github.Repository{Name:"z"},Ahead:2,Status:"AHEAD",Age:&age,PRCount:&n,Commits:[]github.Commit{{SHA:"a",Message:"feat: x",Category:"feature"}},Classification:map[string]int{"feature":1},OpenPRs:[]github.PullRequest{{Number:1,URL:"https://example.com",Draft:true}}},
  {Repository:github.Repository{Name:"A"},Ahead:2,Status:"DIVERGED"},
  {Repository:github.Repository{Name:"current"},Status:"IDENTICAL"},
  {Repository:github.Repository{Name:"none"},Status:"NO RELEASE"},
  {Repository:github.Repository{Name:"behind"},Status:"BEHIND",Behind:1},
  {Repository:github.Repository{Name:"error"},Status:"ERROR",Ahead:3,Error:errors.New("bad"),PRError:errors.New("pr bad")},
 }
 for _,tc:=range []struct{o Options;n,current int}{{Options{},2,1},{Options{All:true},6,1},{Options{PROnly:true},1,1},{Options{PendingOnly:true},2,0}}{
  r:=BuildReport(rows,tc.o)
  if len(r.Repositories)!=tc.n||len(r.Current)!=tc.current||len(r.NoRelease)!=tc.current||r.ExitCode()!=1||len(r.Behind)!=1||len(r.Errors)!=1||len(r.PRErrors)!=1||len(r.WithPRs)!=1{t.Fatal(r)}
  if r.Summary["scanned"]!=6||r.Summary["pending"]!=2||r.Summary["unreleased_commits"]!=4||r.Summary["open_prs"]!=1||r.Summary["current"]!=1||r.Summary["no_release"]!=1||r.Summary["behind"]!=1||r.Summary["errors"]!=1||r.Summary["pr_errors"]!=1||r.Summary["repositories_with_open_prs"]!=1{t.Fatal(r.Summary)}
  if !tc.o.All&&!tc.o.PROnly&&r.Repositories[0].Repo!="A"{t.Fatal(r.Repositories)}
  var b bytes.Buffer
  if err:=r.WriteJSON(&b);err!=nil{t.Fatal(err)}
  var decoded map[string]any
  if err:=json.Unmarshal(b.Bytes(),&decoded);err!=nil{t.Fatal(err)}
  p:=decoded["repositories_with_open_prs"].([]any)[0].(map[string]any)
  if p["age"]!=float64(5)||p["error"]!=nil||p["open_prs"].([]any)[0].(map[string]any)["url"]!="https://example.com"||p["commits"].([]any)[0].(map[string]any)["category"]!="feature"{t.Fatal(p)}
  e:=decoded["errors"].([]any)[0].(map[string]any)
  if e["age"]!="-"||e["open_pr_count"]!=nil||e["error"]!="bad"||e["pr_error"]!="pr bad"||len(e["commits"].([]any))!=0||len(e["classification"].(map[string]any))!=0{t.Fatal(e)}
 }
 if BuildReport(nil,Options{}).ExitCode()!=0{t.Fatal("empty report")}
}
