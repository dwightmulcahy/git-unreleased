package cli

import (
 "fmt"
 "strings"
)

// RenderTerminal receives both the selected report and the default report,
// since PR-only selection must not hide pending commit classifications.
func RenderTerminal(r,defaultReport Report,o Options,color,hyperlinks bool)string{
 var b strings.Builder
 heading:=func(s,shade string){fmt.Fprintln(&b,"\n"+paint(s,shade,color))}
 table:=func(rows []Row){b.WriteString(RepositoryTable(rows,color,hyperlinks))}
 return terminalSections(r,o,defaultReport.Repositories,color,hyperlinks,&b,heading,table)
}

func terminalSections(r Report,o Options,pending []Row,color,hyperlinks bool,b *strings.Builder,heading func(string,string),table func([]Row))string{
 if len(r.Repositories)>0{table(r.Repositories)}else{
  message:="No repositories found with unreleased commits."
  if o.PROnly{message="No repositories found with open pull requests."}
  fmt.Fprintln(b,paint(message,"92",color))
 }
 if o.Links&&len(pending)>0{
  heading("COMPARISON LINKS","96")
  for _,row:=range pending{fmt.Fprintf(b,"  %s: %s\n",paint(safeText(row.Repo),"96",color),safeText(row.URL))}
 }
 if len(pending)>0{
  heading("COMMIT CLASSIFICATION (suggestions are heuristic)","96")
  b.WriteString(ClassificationTable(pending,color))
  if o.Details{
   heading("COMMIT DETAILS","96")
   for _,row:=range pending{
    fmt.Fprintln(b,paint(safeText(row.Repo),"96",color))
    for _,c:=range row.Commits{
     subject,_,_:=strings.Cut(c["message"],"\n")
     sha:=c["sha"];sha=sha[:min(8,len(sha))]
     fmt.Fprintf(b,"    %s [%s] %s\n",paint(safeText(sha),"2",color),safeText(c["category"]),safeText(subject))
    }
   }
  }
 }
 if len(r.WithPRs)>0&&!o.PROnly&&!o.All&&!o.PendingOnly{heading("REPOSITORIES WITH OPEN PULL REQUESTS","96");table(r.WithPRs)}
 if o.Details&&len(r.WithPRs)>0{
  heading("OPEN PULL REQUEST DETAILS","96")
  rows:=r.WithPRs
  if o.PendingOnly{rows=r.Repositories}
  for _,row:=range rows{for _,pr:=range row.OpenPRs{
   draft:="";if pr["draft"]==true{draft=" [draft]"}
   fmt.Fprintf(b,"  %s #%v%s: %s %s\n",safeText(row.Repo),pr["number"],draft,safeText(fmt.Sprint(pr["title"])),safeText(fmt.Sprint(pr["url"])))
  }}
 }
 if !o.All&&!o.PendingOnly&&!o.PROnly{
  for _,section:=range []struct{title,shade string;rows []Row}{{"UP TO DATE","92",r.Current},{"REPOSITORIES WITHOUT RELEASES OR VERSION TAGS","95",r.NoRelease},{"DEFAULT BRANCH BEHIND RELEASE","91",r.Behind}}{
   if len(section.rows)>0{heading(section.title,section.shade);table(section.rows)}
  }
 }
 for _,section:=range []struct{title string;rows []Row;pr bool}{{"ERRORS",r.Errors,false},{"PULL REQUEST LOOKUP ERRORS",r.PRErrors,true}}{
  if len(section.rows)>0{
   heading(section.title,"91")
   for _,row:=range section.rows{
    err:=row.Error;if section.pr{err=row.PRError}
    message:="";if err!=nil{message=*err}
    fmt.Fprintf(b,"  %s: %s\n",safeText(row.Repo),safeText(message))
   }
  }
 }
 heading("SUMMARY","1")
 for _,item:=range []struct{label,key,shade string}{
 {"Repositories scanned","scanned","96"},{"Pending release","pending","93"},{"Up to date","current","92"},{"Without releases","no_release","95"},{"Behind release","behind","91"},{"Errors","errors","91"},{"Unreleased commits","unreleased_commits","93"},{"Open pull requests","open_prs","96"},{"Repos with open PRs","repositories_with_open_prs","96"},{"PR lookup errors","pr_errors","91"},
 }{fmt.Fprintf(b,"  %-24s %s\n",item.label,paint(fmt.Sprint(r.Summary[item.key]),item.shade,color))}
 return b.String()
}
