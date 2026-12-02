package cli

import (
 "strings"
 "testing"
)

func TestRepositoryTable(t *testing.T){
 zero,two:=0,2
 rows:=[]Row{
 {Repo:"alpha",Tag:"v1.0.0",Branch:"main",Ahead:2,Behind:1,OpenPRCount:&two,Status:"DIVERGED",Released:"-",Source:"TAG",Age:"-",NextVersion:"v1.1.0",URL:"https://github.com/a/alpha/compare/v1.0.0...main"},
 {Repo:"beta",Tag:"-",Branch:"main",OpenPRCount:&zero,Status:"NO RELEASE",Released:"-",Source:"-",Age:"-",NextVersion:"-"},
 {Repo:"bad\x1b",Tag:"-",Branch:"main",Status:"ERROR",Age:"-",URL:"https://github.com/a/\x1b"},
 }
 plain:=RepositoryTable(rows,false,false)
 for _,s:=range []string{"REPOSITORY","OPEN PRs","AGE(d)","DIVERGED","NO RELEASE","bad\\x1b","?","v1.1.0"}{if !strings.Contains(plain,s){t.Fatal(s,plain)}}
 if strings.Contains(plain,"\x1b"){t.Fatal(plain)}
 colored:=RepositoryTable(rows,true,true)
 for _,s:=range []string{"\x1b[93m","\x1b[91m","\x1b[96m","\x1b[2m","\x1b[95m","\x1b]8;;https://github.com/a/alpha/compare/"}{if !strings.Contains(colored,s){t.Fatal(s,colored)}}
 if strings.Contains(colored,"https://github.com/a/\x1b"){t.Fatal(colored)}
 if strings.Contains(RepositoryTable(rows,true,false),"\x1b]8;;"){t.Fatal("unexpected hyperlink")}
 if len(strings.Split(strings.TrimSpace(RepositoryTable(nil,false,false)),"\n"))!=2{t.Fatal("empty table")}
}
