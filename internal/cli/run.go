package cli

import (
 "context"
 "errors"
 "flag"
 "fmt"
 "io"
 "strings"
 "sync"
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
 Width int
}

func Run(ctx context.Context,args []string,version string,backend Backend,stdout,stderr io.Writer,env Environment)int{
 var helpBuffer strings.Builder
 o,err:=Parse(args,&helpBuffer)
 if errors.Is(err,flag.ErrHelp){
  writeHelp(stdout,env.StdoutTTY&&!env.NoColor&&!env.DumbTerminal&&!o.NoColor&&!o.JSON)
  return 0
 }
 fmt.Fprint(stderr,helpBuffer.String())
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
 last:="Starting..."
 var mu sync.Mutex
 frame:=0
 render:=func(){
  fmt.Fprintf(stderr,"\r\x1b[2K%s",paint(progressLine(done,len(repos),pending,frame,last,env.Now().Sub(start),env.Width),"96",color&&env.StderrTTY))
  frame++
 }
 stop:=make(chan struct{})
 var wg sync.WaitGroup
 if interactive {
  render()
  wg.Add(1)
  go func(){
   defer wg.Done()
   ticker:=time.NewTicker(100*time.Millisecond)
   defer ticker.Stop()
   for {select {case <-stop:return;case <-ticker.C:mu.Lock();render();mu.Unlock()}}
  }()
 }
 results:=backend.Scan(ctx,repos,o.Workers,start,func(r github.ScanResult){
  mu.Lock()
  defer mu.Unlock()
  done++
  if r.Ahead>0&&r.Status!="ERROR"{pending++}
  last=safeText(r.Repository.Name)
  if interactive{render()}
 })
 close(stop)
 wg.Wait()
 if interactive{fmt.Fprint(stderr,"\r\x1b[2K")}
 fmt.Fprintln(stderr,paint(fmt.Sprintf("✓ Checked %d repositories in %.1fs. %d pending releases.",len(repos),env.Now().Sub(start).Seconds(),pending),"92",color&&env.StderrTTY))
 results=o.FilterCommits(results)
 report:=BuildReport(results,o)
 report.Summary["scanned"]=len(repos)
 if o.JSON{err=report.WriteJSON(stdout)}else{
  _,err=io.WriteString(stdout,RenderTerminal(report,BuildReport(results,Options{}),o,color&&env.StdoutTTY,color&&env.StdoutTTY&&!o.NoHyperlinks))
 }
 if err!=nil{fmt.Fprintln(stderr,safeText(err.Error()));return 1}
 return report.ExitCode()
}

func progressLine(done,total,pending,frame int,last string,elapsed time.Duration,width int)string{
 fraction:=1.0
 if total>0{fraction=float64(done)/float64(total)}
 filled:=int(20*fraction)
 if filled>20{filled=20}
 eta:="--"
 if done>0{eta=fmt.Sprintf("%.1fs",elapsed.Seconds()/float64(done)*float64(max(0,total-done)))}
 line:=fmt.Sprintf("%c %s%s %5.1f%% [%d/%d] Pending: %d | ETA: %s | %s","|/-\\"[frame%4],strings.Repeat("█",filled),strings.Repeat("░",20-filled),fraction*100,done,total,pending,eta,last)
 if width<=0{width=100}
 chars:=[]rune(line)
 if len(chars)>=width{chars=chars[:max(1,width-1)]}
 return string(chars)
}
