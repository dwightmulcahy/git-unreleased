package github

import (
 "context"
 "fmt"
 "net/url"
 "sort"
 "strings"
 "sync"
 "time"

 "github.com/dwightmulcahy/git-unreleased/internal/domain"
)

type PullRequest struct {
 Number int `json:"number"`
 Title string `json:"title"`
 URL string `json:"html_url"`
 Draft bool `json:"draft"`
}

type Commit struct {
 SHA string
 Message string
 Category string
}

type ScanResult struct {
 Repository Repository
 Tag, Source, Released, Status, URL, NextVersion string
 Ahead, Behind int
 Age *int
 Commits []Commit
 Classification map[string]int
 OpenPRs []PullRequest
 PRCount *int
 Error, PRError error
}

type comparison struct {
 Ahead int `json:"ahead_by"`
 Behind int `json:"behind_by"`
 Status string `json:"status"`
 Commits []struct {
  SHA string `json:"sha"`
  Commit struct { Message string `json:"message"` } `json:"commit"`
 } `json:"commits"`
}

func (c Client) CheckRepository(ctx context.Context, repo Repository, today time.Time) ScanResult {
 r := ScanResult{Repository:repo, Tag:"-", Source:"-", Released:"-", Status:"OK", NextVersion:"-", Commits:[]Commit{}, Classification:map[string]int{}, OpenPRs:[]PullRequest{}}
 prefix := "repos/"+repo.FullName
 // Open PRs don't depend on the release/compare chain: fetch them alongside it.
 var pulls [][]PullRequest
 var prErr error
 prDone := make(chan struct{})
 go func(){ defer close(prDone); prErr = c.API(ctx,prefix+"/pulls?state=open&per_page=100",true,&pulls) }()
 if err:=c.compareRepository(ctx,prefix,today,&r);err!=nil { r.Status="ERROR";r.Error=err }
 <-prDone
 if err := prErr; err != nil {
  r.PRError=err
 } else {
  byNumber:=map[int]PullRequest{}
  for _,page:=range pulls { for _,p:=range page { byNumber[p.Number]=p } }
  for _,p:=range byNumber { r.OpenPRs=append(r.OpenPRs,p) }
  sort.Slice(r.OpenPRs,func(i,j int)bool{return r.OpenPRs[i].Number<r.OpenPRs[j].Number})
  n:=len(r.OpenPRs)
  r.PRCount=&n
 }
 return r
}

func (c Client) compareRepository(ctx context.Context,prefix string,today time.Time,r *ScanResult) error {
 var release struct { Tag string `json:"tag_name"`; Published string `json:"published_at"` }
 if err:=c.API(ctx,prefix+"/releases/latest",false,&release);err!=nil {
  if !strings.Contains(err.Error(),"HTTP 404"){return err}
  var pages [][]struct{Name string `json:"name"`}
  if err:=c.API(ctx,prefix+"/tags?per_page=100",true,&pages);err!=nil{return err}
  var best domain.Version
  for _,page:=range pages {for _,tag:=range page {
   v,ok:=domain.ParseVersion(tag.Name)
   if ok && (r.Source=="-" || v.Compare(best)>0){best=v;r.Tag=tag.Name;r.Source="TAG"}
  }}
  if r.Source=="-"{r.Status="NO RELEASE";return nil}
 } else {
  r.Tag=release.Tag;r.Source="RELEASE"
  if release.Published!="" {
   published,err:=time.Parse(time.RFC3339,release.Published)
   if err!=nil{return err}
   r.Released=published.Format("2006-01-02")
   day:=time.Date(today.Year(),today.Month(),today.Day(),0,0,0,0,time.UTC)
   date:=time.Date(published.Year(),published.Month(),published.Day(),0,0,0,0,time.UTC)
   age:=int(day.Sub(date).Hours()/24);r.Age=&age
  }
 }
 path:=url.PathEscape(r.Tag)+"..."+url.PathEscape(r.Repository.DefaultBranch)
 endpoint:=prefix+"/compare/"+path+"?per_page=100"
 var cmp comparison
 if err:=c.API(ctx,endpoint,false,&cmp);err!=nil{return err}
 r.Ahead=cmp.Ahead;r.Behind=cmp.Behind;r.Status=strings.ToUpper(cmp.Status)
 r.URL="https://github.com/"+r.Repository.FullName+"/compare/"+path
 if r.Ahead==0{return nil}
 raw:=cmp.Commits
 if len(raw)<r.Ahead {
  // page 1 is already in hand: only fetch the rest
  var pages []comparison
  if err:=c.API(ctx,endpoint+"&page=2",true,&pages);err!=nil{return err}
  for _,page:=range pages {raw=append(raw,page.Commits...)}
 }
 positions:=map[string]int{}
 unique:=raw[:0]
 for _,item:=range raw {
  if i,ok:=positions[item.SHA];ok {unique[i]=item} else {positions[item.SHA]=len(unique);unique=append(unique,item)}
 }
 if len(unique)!=r.Ahead{return fmt.Errorf("Incomplete commit comparison; retry scan")}
 categories:=make([]string,0,len(unique))
 for _,item:=range unique {
  kind:=domain.Classify(item.Commit.Message)
  r.Commits=append(r.Commits,Commit{item.SHA,item.Commit.Message,kind})
  r.Classification[kind]++
  categories=append(categories,kind)
 }
 r.NextVersion=domain.SuggestVersion(r.Tag,categories)
 return nil
}

// Scan bounds concurrent API work (each worker keeps at most two requests in
// flight) and preserves input ordering. Progress is
// called serially as results arrive; cancellation propagates to gh requests.
func (c Client) Scan(ctx context.Context,repos []Repository,workers int,today time.Time,progress func(ScanResult)) []ScanResult {
 if workers<1 {workers=1}
 type completed struct{index int; result ScanResult}
 jobs:=make(chan int,len(repos))
 done:=make(chan completed,len(repos))
 for i:=range repos {jobs<-i};close(jobs)
 var wg sync.WaitGroup
 for i:=0;i<min(workers,len(repos));i++ {
  wg.Add(1)
  go func(){defer wg.Done();for index:=range jobs {done<-completed{index,c.CheckRepository(ctx,repos[index],today)}}}()
 }
 go func(){wg.Wait();close(done)}()
 results:=make([]ScanResult,len(repos))
 for item:=range done {results[item.index]=item.result;if progress!=nil{progress(item.result)}}
 return results
}
