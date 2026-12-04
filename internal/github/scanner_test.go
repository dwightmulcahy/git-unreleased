package github

import (
 "context"
 "errors"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)

func TestCheckRepository(t *testing.T) {
 for _,mode:=range []string{"release","tag","none","release-error","tag-error","date-error","compare-error","page-error","incomplete","identical","pr-error"} {
  t.Run(mode,func(t *testing.T){
   c:=Client{Run:func(_ context.Context,args ...string)([]byte,error){
    endpoint:=args[1]
    switch {
    case strings.Contains(endpoint,"/pulls?"):
     if mode=="pr-error"{return nil,errors.New("PR failure")}
     return []byte(`[[{"number":3},{"number":1}],[{"number":3,"draft":true}]]`),nil
    case strings.HasSuffix(endpoint,"/releases/latest"):
     switch mode {
     case "tag","none","tag-error":return nil,errors.New("HTTP 404")
     case "release-error":return nil,errors.New("HTTP 403")
     case "date-error":return []byte(`{"tag_name":"v1.0.0","published_at":"invalid"}`),nil
     case "identical":return []byte(`{"tag_name":"v1.0.0"}`),nil
     default:return []byte(`{"tag_name":"v1.0.0","published_at":"2026-01-01T00:00:00Z"}`),nil
     }
    case strings.Contains(endpoint,"/tags?"):
     if mode=="tag-error"{return nil,errors.New("tags failed")}
     if mode=="none"{return []byte(`[[{"name":"unstable"}]]`),nil}
     return []byte(`[[{"name":"v1.0.0"},{"name":"v2.0.0"}],[{"name":"v1.1.0"},{"name":"bad"}]]`),nil
    case strings.Contains(endpoint,"/compare/"):
     if mode=="compare-error"{return nil,errors.New("compare failed")}
     if mode=="identical"{return []byte(`{"status":"identical"}`),nil}
     if len(args)>2 {
      if !strings.HasSuffix(endpoint,"?per_page=100&page=2"){return nil,errors.New("refetched page 1: "+endpoint)}
      if mode=="page-error"{return nil,errors.New("page failed")}
      if mode=="incomplete"{return []byte(`[]`),nil}
      return []byte(`[{"commits":[{"sha":"a","commit":{"message":"fix: old"}}]},{"commits":[{"sha":"a","commit":{"message":"feat: new"}},{"sha":"b","commit":{"message":"docs: x"}}]}]`),nil
     }
     return []byte(`{"ahead_by":2,"behind_by":1,"status":"diverged","commits":[{"sha":"a"}]}`),nil
    }
    return nil,errors.New("unexpected endpoint")
   }}
   got:=c.CheckRepository(context.Background(),Repository{FullName:"a/b",DefaultBranch:"feature/x"},time.Date(2026,1,3,0,0,0,0,time.UTC))
   switch mode {
   case "release-error","tag-error","date-error","compare-error","page-error","incomplete":
    if got.Error==nil||got.Status!="ERROR"{t.Fatal(got)}
   case "none":if got.Status!="NO RELEASE"{t.Fatal(got)}
   case "identical":if got.Status!="IDENTICAL"||got.Ahead!=0{t.Fatal(got)}
   default:
    if got.Error!=nil||got.Status!="DIVERGED"||got.Ahead!=2||got.Behind!=1||got.Classification["feature"]!=1||len(got.Commits)!=2||!strings.Contains(got.URL,"feature%2Fx"){t.Fatal(got)}
    if mode=="tag" {if got.Tag!="v2.0.0"||got.NextVersion!="v2.1.0"||got.Age!=nil{t.Fatal(got)}} else {if got.Age==nil||*got.Age!=2||got.NextVersion!="v1.1.0"{t.Fatal(got)}}
   }
   if mode=="pr-error"{if got.PRCount!=nil||got.PRError==nil{t.Fatal(got)}}else{if got.PRCount==nil||*got.PRCount!=2||got.OpenPRs[0].Number!=1||!got.OpenPRs[1].Draft{t.Fatal(got)}}
  })
 }
}

func TestScan(t *testing.T){
 var active,peak atomic.Int32
 c:=Client{Run:func(ctx context.Context,args ...string)([]byte,error){
  n:=active.Add(1);defer active.Add(-1)
  for old:=peak.Load();n>old&&!peak.CompareAndSwap(old,n);old=peak.Load(){}
  time.Sleep(time.Millisecond)
  if strings.Contains(args[1],"/pulls?"){return []byte("[]"),nil}
  return nil,errors.New("failure")
 }}
 repos:=[]Repository{{Name:"a"},{Name:"b"},{Name:"c"}}
 for _,workers:=range []int{0,2}{
  peak.Store(0)
  count:=0
  got:=c.Scan(context.Background(),repos,workers,time.Now(),func(ScanResult){count++})
  // each worker has at most two requests in flight: open PRs alongside the release/compare chain
  if count!=3||len(got)!=3||peak.Load()>int32(2*max(1,workers)){t.Fatal(count,got,peak.Load())}
  for i,r:=range got{if r.Repository.Name!=repos[i].Name||r.Error==nil{t.Fatal(r)}}
 }
 if len(c.Scan(context.Background(),nil,2,time.Now(),nil))!=0{t.Fatal("empty scan")}
 if len(c.Scan(context.Background(),repos[:1],1,time.Now(),nil))!=1{t.Fatal("single scan")}
}
