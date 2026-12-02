package cli

import (
 "errors"
 "strings"
 "testing"
 "github.com/dwightmulcahy/git-unreleased/internal/github"
)

func TestRenderTerminal(t *testing.T){
 n:=2
 rows:=[]github.ScanResult{
 {Repository:github.Repository{Name:"pending"},Ahead:2,Status:"AHEAD",URL:"https://github.com/a/b",Commits:[]github.Commit{{SHA:"123456789",Message:"feat: test\nbody",Category:"feature"}},Classification:map[string]int{"feature":1},PRCount:&n,OpenPRs:[]github.PullRequest{{Number:1,Draft:true,Title:"draft"},{Number:2,Title:"normal"}}},
 {Repository:github.Repository{Name:"current"},Status:"IDENTICAL",PRCount:&n,OpenPRs:[]github.PullRequest{{Number:3,Title:"current PR"}}},
 {Repository:github.Repository{Name:"none"},Status:"NO RELEASE"},
 {Repository:github.Repository{Name:"behind"},Status:"BEHIND",Behind:1},
 {Repository:github.Repository{Name:"bad"},Status:"ERROR",Error:errors.New("bad scan"),PRError:errors.New("bad PR")},
 }
 base:=BuildReport(rows,Options{})
 o:=Options{Details:true,Links:true}
 s:=RenderTerminal(base,base,o,false,false)
 for _,want:=range []string{"COMPARISON LINKS","COMMIT CLASSIFICATION","COMMIT DETAILS","12345678 [feature] feat: test","REPOSITORIES WITH OPEN PULL REQUESTS","OPEN PULL REQUEST DETAILS","#1 [draft]","#2: normal","UP TO DATE","REPOSITORIES WITHOUT RELEASES OR VERSION TAGS","DEFAULT BRANCH BEHIND RELEASE","ERRORS","bad scan","PULL REQUEST LOOKUP ERRORS","bad PR","SUMMARY"}{if !strings.Contains(s,want){t.Fatal(want,s)}}
 if strings.Contains(s,"body"){t.Fatal(s)}
 for _,o:=range []Options{{PROnly:true,Details:true},{All:true},{PendingOnly:true,Details:true}}{
  s:=RenderTerminal(BuildReport(rows,o),base,o,true,true)
  if !strings.Contains(s,"COMMIT CLASSIFICATION")||strings.Contains(s,"UP TO DATE")||strings.Contains(s,"REPOSITORIES WITH OPEN PULL REQUESTS"){t.Fatal(s)}
  if o.PendingOnly&&strings.Contains(s,"current PR"){t.Fatal(s)}
 }
 for _,o:=range []Options{{},{PROnly:true}}{
  r:=BuildReport(nil,o)
  s:=RenderTerminal(r,r,o,false,false)
  want:="No repositories found with unreleased commits."
  if o.PROnly{want="No repositories found with open pull requests."}
  if !strings.Contains(s,want)||strings.Contains(s,"COMMIT CLASSIFICATION"){t.Fatal(s)}
 }
 // Defensive rendering of malformed error rows.
 r:=BuildReport(nil,Options{})
 r.Errors=[]Row{{Repo:"bad"}}
 if !strings.Contains(RenderTerminal(r,r,Options{},false,false),"bad:"){t.Fatal("missing error")}
}
