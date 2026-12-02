package cli

import (
 "io"
 "testing"
 "reflect"
 "github.com/dwightmulcahy/git-unreleased/internal/github"
)

func TestParse(t *testing.T){
 o,err:=Parse([]string{"--owner","alice","--repo","a","--repo","b","--workers","8","--version","--details","--pr-only","--include-archived","--include-forks","--json","--links","--no-color","--no-progress","--no-hyperlinks"},io.Discard)
 if err!=nil||o.Owner!="alice"||o.Workers!=8||!reflect.DeepEqual(o.Repos,[]string{"a","b"})||!o.Version||!o.Details||!o.PROnly||!o.IncludeArchived||!o.IncludeForks||!o.JSON||!o.Links||!o.NoColor||!o.NoProgress||!o.NoHyperlinks{t.Fatal(o,err)}
 o,err=Parse(nil,io.Discard)
 if err!=nil||o.Workers!=4{t.Fatal(o,err)}
 for _,args:=range [][]string{{"--unknown"},{"--help"},{"extra"},{"--workers","0"},{"--workers","bad"},{"--all","--pending-only"},{"--pr-only","--all"},{"--pr-only","--pending-only"}}{
  if _,err:=Parse(args,io.Discard);err==nil{t.Fatal(args)}
 }
}

func TestFilter(t *testing.T){
 repos:=[]github.Repository{{Name:"Alpha"},{Name:"Beta",Archived:true},{Name:"Gamma",Fork:true},{Name:"Delta"}}
 for _,tc:=range []struct{o Options;want []string;err string}{
  {Options{},[]string{"Alpha","Delta"},""},
  {Options{IncludeArchived:true,IncludeForks:true},[]string{"Alpha","Beta","Gamma","Delta"},""},
  {Options{Repos:[]string{"owner/ALPHA","alpha"}},[]string{"Alpha"},""},
  {Options{Repos:[]string{"z","beta"}},nil,"Repositories not found or excluded: beta, z"},
 }{
  got,err:=tc.o.Filter(repos)
  if tc.err!=""{if err==nil||err.Error()!=tc.err{t.Fatal(err)};continue}
  if err!=nil{t.Fatal(err)}
  names:=make([]string,0)
  for _,r:=range got{names=append(names,r.Name)}
  if !reflect.DeepEqual(names,tc.want){t.Fatal(names,tc.want)}
 }
}
