package cli

import (
 "context"
 "errors"
 "flag"
 "fmt"
 "io"
 "time"

 "github.com/dwightmulcahy/git-unreleased/internal/github"
)

type Backend interface {
 Repositories(context.Context,string)([]github.Repository,error)
 Scan(context.Context,[]github.Repository,int,time.Time,func(github.ScanResult))[]github.ScanResult
}

type Environment struct {
 StdoutTTY, StderrTTY, NoColor, DumbTerminal bool
 Now func() time.Time
}

func Run(ctx context.Context,args []string,version string,backend Backend,stdout,stderr io.Writer,env Environment)int{
 o,err:=Parse(args,stderr)
 if errors.Is(err,flag.ErrHelp){return 0}
 if err!=nil{fmt.Fprintln(stderr,err);return 2}
 if o.Version{fmt.Fprintln(stdout,"git-unreleased "+version);return 0}
 repos,err:=backend.Repositories(ctx,o.Owner)
 if err!=nil{fmt.Fprintf(stderr,"Unable to retrieve repositories: %s\n",safeText(err.Error()));return 1}
 repos,err=o.Filter(repos)
 if err!=nil{fmt.Fprintln(stderr,safeText(err.Error()));return 1}
 color:=!o.NoColor&&!o.JSON&&!env.NoColor&&!env.DumbTerminal
 interactive:=env.StderrTTY&&!o.NoProgress&&!o.JSON&&!env.DumbTerminal
 start:=env.Now()
 fmt.Fprintf(stderr,"Checking %d repositories...\n",len(repos))
 done,pending:=0,0
 results:=backend.Scan(ctx,repos,o.Workers,start,func(r github.ScanResult){
  done++
  if r.Ahead>0&&r.Status!="ERROR"{pending++}
  if interactive{fmt.Fprintf(stderr,"\r\x1b[2K%s",paint(fmt.Sprintf("[%d/%d] Pending: %d | %s",done,len(repos),pending,safeText(r.Repository.Name)),"96",color&&env.StderrTTY))}
 })
 if interactive{fmt.Fprint(stderr,"\r\x1b[2K")}
 fmt.Fprintln(stderr,paint(fmt.Sprintf("✓ Checked %d repositories in %.1fs. %d pending releases.",len(repos),env.Now().Sub(start).Seconds(),pending),"92",color&&env.StderrTTY))
 report:=BuildReport(results,o)
 if o.JSON{err=report.WriteJSON(stdout)}else{
  _,err=io.WriteString(stdout,RenderTerminal(report,BuildReport(results,Options{}),o,color&&env.StdoutTTY,color&&env.StdoutTTY&&!o.NoHyperlinks))
 }
 if err!=nil{fmt.Fprintln(stderr,safeText(err.Error()));return 1}
 return report.ExitCode()
}
