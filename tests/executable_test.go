package tests

import (
 "encoding/json"
 "os"
 "os/exec"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

const fakeGH = `#!/bin/sh
case "$2" in
 user) echo '{"login":"alice"}';;
 user/repos\?*) echo '[[{"name":"pending","full_name":"alice/pending","default_branch":"main","owner":{"login":"alice"}},{"name":"current","full_name":"alice/current","default_branch":"main","owner":{"login":"alice"}}],[{"name":"tag","full_name":"alice/tag","default_branch":"main","owner":{"login":"alice"}},{"name":"none","full_name":"alice/none","default_branch":"main","owner":{"login":"alice"}},{"name":"behind","full_name":"alice/behind","default_branch":"main","owner":{"login":"alice"}},{"name":"archived","full_name":"alice/archived","default_branch":"main","owner":{"login":"alice"},"archived":true},{"name":"fork","full_name":"alice/fork","default_branch":"main","owner":{"login":"alice"},"fork":true}]]';;
 */pending/pulls\?*) echo '[[{"number":2,"title":"Draft","html_url":"https://example.com/2","draft":true}]]';;
 */pulls\?*) echo '[[]]';;
 */tag/releases/latest|*/none/releases/latest) echo 'HTTP 404' >&2; exit 1;;
 */releases/latest) echo '{"tag_name":"v1.2.3","published_at":"2026-01-01T00:00:00Z"}';;
 */tag/tags\?*) echo '[[{"name":"v1.0.0"},{"name":"v2.0.0-rc.1"}],[{"name":"v1.2.3"}]]';;
 */tags\?*) echo '[[]]';;
 */pending/compare/*page=2|*/tag/compare/*page=2) echo '[{"commits":[{"sha":"123456abc","commit":{"message":"fix: example"}}]}]';;
 */pending/compare/*|*/tag/compare/*) echo '{"ahead_by":2,"behind_by":0,"status":"ahead","commits":[{"sha":"abcdef123","commit":{"message":"feat: example"}}]}';;
 */behind/compare/*) echo '{"ahead_by":0,"behind_by":1,"status":"behind","commits":[]}';;
 */compare/*) echo '{"ahead_by":0,"behind_by":0,"status":"identical","commits":[]}';;
 *) echo "unexpected endpoint $2" >&2; exit 1;;
esac
`

func TestExecutable(t *testing.T){
 dir:=t.TempDir()
 binary:=filepath.Join(dir,"git-unreleased")
 cmd:=exec.Command("go","build","-o",binary,"../cmd/git-unreleased")
 if out,err:=cmd.CombinedOutput();err!=nil{t.Fatal(err,string(out))}
 if err:=os.WriteFile(filepath.Join(dir,"gh"),[]byte(fakeGH),0700);err!=nil{t.Fatal(err)}
 t.Setenv("PATH",dir+string(os.PathListSeparator)+os.Getenv("PATH"))
 t.Setenv("NO_COLOR","1")
 for _,tc:=range []struct{args string;code int;names []string;scanned int}{
 {"",0,[]string{"pending","tag"},5},
 {"--all",0,[]string{"pending","tag","behind","current","none"},5},
 {"--pending-only",0,[]string{"pending","tag"},5},
 {"--pr-only",0,[]string{"pending"},5},
 {"--repo ALICE/tag",0,[]string{"tag"},1},
 {"--include-archived --include-forks",0,[]string{"pending","tag"},7},
 {"--owner alice --workers 1",0,[]string{"pending","tag"},5},
 {"--repo missing",1,nil,0},
 {"--workers 0",2,nil,0},
 {"--all --pending-only",2,nil,0},
 {"--min-bump major",0,[]string{},5},
 {"--min-bump minor",0,[]string{"pending","tag"},5},
 {"--min-bump patch",0,[]string{"pending","tag"},5},
 {"--min-bump review",0,[]string{"pending","tag"},5},
 {"--type fix,docs",0,[]string{"pending","tag"},5},
 {"--type docs --type feature",0,[]string{"pending","tag"},5},
 {"--min-bump minor --type docs",0,[]string{},5},
 {"--type fix --pr-only",0,[]string{"pending"},5},
 {"--min-bump bad",2,nil,0},
 {"--type bad",2,nil,0},
 {"-m minor -t feature",0,[]string{"pending","tag"},5},
 {"-p -t fix",0,[]string{"pending"},5},
 {"-a -A -F",0,[]string{"pending","tag","archived","behind","current","fork","none"},7},
 {"-o alice -w 1 -r pending",0,[]string{"pending"},1},
 {"-d -l -C -P -H",0,[]string{"pending","tag"},5},
 {"-u",0,[]string{"pending","tag"},5},
 }{
 t.Run(tc.args,func(t *testing.T){
  cmd:=exec.Command(binary,append([]string{"--json","--no-progress"},strings.Fields(tc.args)...)...)
  out,err:=cmd.Output()
  code:=0
  if err!=nil{if e,ok:=err.(*exec.ExitError);ok{code=e.ExitCode()}else{t.Fatal(err)}}
  if code!=tc.code{t.Fatalf("exit %d expected %d: %v %s",code,tc.code,err,out)}
  if code!=0{return}
  var report struct{
   Repositories []struct{Repo string;Ahead int;Classification map[string]int;Tag string;OpenPRCount *int `json:"open_pr_count"`} `json:"repositories"`
   Summary map[string]int
  }
  if err:=json.Unmarshal(out,&report);err!=nil{t.Fatal(err,string(out))}
  names:=[]string{}
  for _,row:=range report.Repositories{
   names=append(names,row.Repo)
   if row.Repo=="pending"||row.Repo=="tag"{
    if row.Ahead!=2||row.Tag!="v1.2.3"||row.Classification["feature"]!=1||row.Classification["fix"]!=1{t.Fatal(row)}
   }
  }
  if !reflect.DeepEqual(names,tc.names)||report.Summary["scanned"]!=tc.scanned{t.Fatal(names,report.Summary)}
 })
 }
}
