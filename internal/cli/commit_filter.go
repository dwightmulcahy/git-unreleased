package cli

import "github.com/dwightmulcahy/git-unreleased/internal/github"

var bumpLevels = map[string]int{"review":1,"patch":2,"minor":3,"major":4}
var commitTypes = map[string]bool{"breaking":true,"feature":true,"fix":true,"dependency":true,"refactor":true,"build":true,"docs":true,"ci":true,"test":true,"chore":true,"style":true,"other":true}

func (o Options) FilterCommits(results []github.ScanResult) []github.ScanResult {
 if o.MinBump=="" && len(o.Types)==0{return results}
 selected:=make([]github.ScanResult,0,len(results))
 for _,r:=range results{
  if r.Status=="ERROR" || r.PRError!=nil {selected=append(selected,r);continue}
  level:=0
  for kind,count:=range r.Classification{
   if count<=0{continue}
   rank:=1
   switch kind{
   case "breaking":rank=4
   case "feature":rank=3
   case "fix","dependency","refactor","build","other":rank=2
   }
   level=max(level,rank)
  }
  matches:=len(o.Types)==0
  for _,kind:=range o.Types{if r.Classification[kind]>0{matches=true}}
  if level>=bumpLevels[o.MinBump] && matches{selected=append(selected,r)}
 }
 return selected
}
