package cli

import (
 "fmt"
 "io"
)

func writeHelp(w io.Writer, color bool) {
 heading:=func(s string){fmt.Fprintln(w,"\n"+paint(s,"1;96",color))}
 option:=func(name,description string){
  fmt.Fprintf(w,"  %s  %s\n",paint(fmt.Sprintf("%-26s",name),"92",color),description)
 }
 fmt.Fprintln(w,paint("git-unreleased","1;96",color)+"  |  Find repositories ready for release")
 heading("Usage")
 fmt.Fprintln(w,"  git unreleased [options]")
 heading("REPOSITORY SELECTION")
 option("-o, --owner OWNER","GitHub owner (default: authenticated user)")
 option("-r, --repo REPO","Select a repository (repeatable)")
 option("-a, --all","Show all scanned repositories")
 option("-u, --pending-only","Hide current and unversioned repositories")
 option("-p, --pr-only","Only repositories with open pull requests")
 option("-A, --include-archived","Include archived repositories")
 option("-F, --include-forks","Include forks")
 heading("RELEASE FILTERS")
 option("-m, --min-bump LEVEL","Minimum bump: review, patch, minor, major")
 option("-t, --type TYPES","Commit types (comma-separated, repeatable)")
 fmt.Fprintln(w,"      Types: breaking, feature, fix, dependency, refactor, build,")
 fmt.Fprintln(w,"             docs, ci, test, chore, style, other")
 heading("OUTPUT & DISPLAY")
 option("-d, --details","Show commit and pull request details")
 option("-j, --json","Machine-readable JSON")
 option("-l, --links","Show comparison URLs")
 option("-C, --no-color","Disable color")
 option("-P, --no-progress","Disable interactive progress")
 option("-H, --no-hyperlinks","Disable terminal hyperlinks")
 heading("GENERAL")
 option("-w, --workers N","Concurrent workers (default: 8)")
 option("-v, --version","Show version")
 option("-h, --help","Show this help")
 heading("EXAMPLES")
 for _,example:=range []string{"git unreleased -m minor -d","git unreleased -t fix,dependency","git unreleased -r my-repo -j","git unreleased -p"}{
  fmt.Fprintln(w,"  "+paint(example,"96",color))
 }
 fmt.Fprintln(w)
}
