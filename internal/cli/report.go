package cli

import (
 "encoding/json"
 "io"
 "sort"
 "strings"

 "github.com/dwightmulcahy/git-unreleased/internal/github"
)

type Row struct {
 Repo string `json:"repo"`
 Branch string `json:"branch"`
 Tag string `json:"tag"`
 Ahead int `json:"ahead"`
 Behind int `json:"behind"`
 Released string `json:"released"`
 Status string `json:"status"`
 URL string `json:"url"`
 Error *string `json:"error"`
 Source string `json:"source"`
 Age any `json:"age"`
 NextVersion string `json:"next_version"`
 Commits []map[string]string `json:"commits"`
 Classification map[string]int `json:"classification"`
 OpenPRCount *int `json:"open_pr_count"`
 OpenPRs []map[string]any `json:"open_prs"`
 PRError *string `json:"pr_error"`
}

func errorText(err error)*string{
 if err==nil{return nil}
 s:=err.Error();return &s
}

func rowFrom(r github.ScanResult) Row {
 row:=Row{Repo:r.Repository.Name,Branch:r.Repository.DefaultBranch,Tag:r.Tag,Ahead:r.Ahead,Behind:r.Behind,Released:r.Released,Status:r.Status,URL:r.URL,Error:errorText(r.Error),Source:r.Source,Age:"-",NextVersion:r.NextVersion,Commits:[]map[string]string{},Classification:map[string]int{},OpenPRCount:r.PRCount,OpenPRs:[]map[string]any{},PRError:errorText(r.PRError)}
 if r.Age!=nil{row.Age=*r.Age}
 for _,c:=range r.Commits{row.Commits=append(row.Commits,map[string]string{"sha":c.SHA,"message":c.Message,"category":c.Category})}
 for k,v:=range r.Classification{row.Classification[k]=v}
 for _,p:=range r.OpenPRs{row.OpenPRs=append(row.OpenPRs,map[string]any{"number":p.Number,"title":p.Title,"url":p.URL,"draft":p.Draft})}
 return row
}

type Report struct {
 Repositories []Row `json:"repositories"`
 Current []Row `json:"current"`
 NoRelease []Row `json:"no_release"`
 Behind []Row `json:"behind"`
 Errors []Row `json:"errors"`
 Summary map[string]int `json:"summary"`
 WithPRs []Row `json:"repositories_with_open_prs"`
 PRErrors []Row `json:"pr_errors"`
}

func BuildReport(results []github.ScanResult,o Options) Report {
 all:=make([]Row,0,len(results))
 for _,r:=range results{all=append(all,rowFrom(r))}
 sort.SliceStable(all,func(i,j int)bool{
  if all[i].Ahead!=all[j].Ahead{return all[i].Ahead>all[j].Ahead}
  return strings.ToLower(all[i].Repo)<strings.ToLower(all[j].Repo)
 })
 report:=Report{Repositories:[]Row{},Current:[]Row{},NoRelease:[]Row{},Behind:[]Row{},Errors:[]Row{},WithPRs:[]Row{},PRErrors:[]Row{},Summary:map[string]int{"scanned":len(all),"pending":0,"current":0,"no_release":0,"behind":0,"errors":0,"unreleased_commits":0,"open_prs":0,"repositories_with_open_prs":0,"pr_errors":0}}
 s:=report.Summary
 for _,r:=range all{
  pending:=r.Ahead>0&&r.Status!="ERROR"
  withPR:=r.OpenPRCount!=nil&&*r.OpenPRCount>0
  if pending{s["pending"]++;s["unreleased_commits"]+=r.Ahead}
  if r.Status=="IDENTICAL"{s["current"]++;if !o.PendingOnly{report.Current=append(report.Current,r)}}
  if r.Status=="NO RELEASE"{s["no_release"]++;if !o.PendingOnly{report.NoRelease=append(report.NoRelease,r)}}
  if r.Behind>0&&r.Ahead==0&&r.Status!="ERROR"{s["behind"]++;report.Behind=append(report.Behind,r)}
  if r.Status=="ERROR"{s["errors"]++;report.Errors=append(report.Errors,r)}
  if r.PRError!=nil{s["pr_errors"]++;report.PRErrors=append(report.PRErrors,r)}
  if r.OpenPRCount!=nil{s["open_prs"]+=*r.OpenPRCount}
  if withPR{s["repositories_with_open_prs"]++;report.WithPRs=append(report.WithPRs,r)}
  if (o.PROnly&&withPR)||(!o.PROnly&&(o.All||pending)){report.Repositories=append(report.Repositories,r)}
 }
 return report
}

func (r Report) ExitCode()int{
 if len(r.Errors)>0||len(r.PRErrors)>0{return 1}
 return 0
}

func (r Report) WriteJSON(w io.Writer)error{
 e:=json.NewEncoder(w)
 e.SetIndent("","  ")
 e.SetEscapeHTML(false)
 return e.Encode(r)
}
