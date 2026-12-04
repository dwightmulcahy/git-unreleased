package cli

import (
 "flag"
 "fmt"
 "io"
 "sort"
 "strings"

 "github.com/dwightmulcahy/git-unreleased/internal/github"
)

type Options struct {
 Owner string
 MinBump string
 Types []string
 Repos []string
 Workers int
 Version, Details, PROnly, PendingOnly, All, IncludeArchived, IncludeForks, JSON, Links, NoColor, NoProgress, NoHyperlinks bool
}

func Parse(args []string, stderr io.Writer) (Options,error) {
 var o Options
 f:=flag.NewFlagSet("git-unreleased",flag.ContinueOnError)
 f.SetOutput(stderr)
 f.Usage=func(){writeHelp(stderr,false)}
 f.StringVar(&o.Owner,"owner","","Owner (defaults to authenticated GitHub user)")
 f.Func("repo","Filter by repository name (repeatable)",func(s string)error{o.Repos=append(o.Repos,s);return nil})
 f.Func("min-bump","Minimum release significance (review, patch, minor, major)",func(s string)error{
  if bumpLevels[s]==0{return fmt.Errorf("invalid minimum bump: %s",s)}
  o.MinBump=s;return nil
 })
 f.Func("type","Commit types (comma-separated, repeatable)",func(s string)error{
  for _,kind:=range strings.Split(s,","){
   kind=strings.TrimSpace(kind)
   if !commitTypes[kind]{return fmt.Errorf("invalid commit type: %s",kind)}
   o.Types=append(o.Types,kind)
  }
  return nil
 })
 f.IntVar(&o.Workers,"workers",8,"Concurrent workers")
 for _,b:=range []struct{name,help string;target *bool}{
 {"version","Show version",&o.Version},{"details","Show commit and PR details",&o.Details},{"pr-only","Only repositories with open PRs",&o.PROnly},{"pending-only","Hide current and unversioned repositories",&o.PendingOnly},{"all","Show all scanned repositories",&o.All},{"include-archived","Include archived repositories",&o.IncludeArchived},{"include-forks","Include forks",&o.IncludeForks},{"json","Machine-readable results",&o.JSON},{"links","Show comparison URLs",&o.Links},{"no-color","Disable color",&o.NoColor},{"no-progress","Disable interactive progress",&o.NoProgress},{"no-hyperlinks","Disable terminal hyperlinks",&o.NoHyperlinks},
 }{f.BoolVar(b.target,b.name,false,b.help)}
 for long,short:=range map[string]string{"version":"v","owner":"o","details":"d","pr-only":"p","repo":"r","pending-only":"u","all":"a","include-archived":"A","include-forks":"F","json":"j","links":"l","workers":"w","no-color":"C","no-progress":"P","no-hyperlinks":"H","min-bump":"m","type":"t"}{
  original:=f.Lookup(long)
  f.Var(original.Value,short,original.Usage+" (alias for --"+long+")")
 }
 if err:=f.Parse(args);err!=nil{return o,err}
 if f.NArg()!=0{return o,fmt.Errorf("unexpected arguments: %s",strings.Join(f.Args()," "))}
 if o.Workers<1{return o,fmt.Errorf("--workers must be at least 1")}
 if o.All&&o.PendingOnly{return o,fmt.Errorf("--all and --pending-only cannot be combined")}
 if o.PROnly&&(o.All||o.PendingOnly){return o,fmt.Errorf("--pr-only cannot be combined with --all or --pending-only")}
 return o,nil
}

func (o Options) Filter(repos []github.Repository)([]github.Repository,error){
 wanted:=map[string]bool{}
 for _,name:=range o.Repos{
  parts:=strings.Split(strings.ToLower(name),"/")
  wanted[parts[len(parts)-1]]=true
 }
 found:=map[string]bool{}
 result:=make([]github.Repository,0)
 for _,repo:=range repos{
  if (!o.IncludeArchived&&repo.Archived)||(!o.IncludeForks&&repo.Fork){continue}
  name:=strings.ToLower(repo.Name)
  if len(wanted)>0&&!wanted[name]{continue}
  found[name]=true
  result=append(result,repo)
 }
 var missing []string
 for name:=range wanted{if !found[name]{missing=append(missing,name)}}
 if len(missing)>0{sort.Strings(missing);return nil,fmt.Errorf("Repositories not found or excluded: %s",strings.Join(missing,", "))}
 return result,nil
}
