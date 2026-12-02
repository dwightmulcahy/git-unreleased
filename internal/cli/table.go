package cli

import (
 "fmt"
 "strconv"
 "strings"
 "unicode/utf8"
)

type tableCell struct { value, shade string }

func repositoryCells(r Row) []tableCell {
 count:="?"
 prShade:="91"
 if r.OpenPRCount!=nil {
  count=strconv.Itoa(*r.OpenPRCount)
  prShade="2"
  if *r.OpenPRCount>0{prShade="96"}
 }
 ahead,behind:="2","2"
 if r.Ahead!=0{ahead="93"}
 if r.Behind!=0{behind="91"}
 status:=map[string]string{"AHEAD":"93","IDENTICAL":"92","NO RELEASE":"95","ERROR":"91","BEHIND":"91","DIVERGED":"91"}[r.Status]
 return []tableCell{
 {r.Repo,"96"},{r.Tag,"96"},{r.Branch,""},{strconv.Itoa(r.Ahead),ahead},{strconv.Itoa(r.Behind),behind},{count,prShade},{r.Released,""},{r.Status,status},{r.Source,""},{fmt.Sprint(r.Age),""},{r.NextVersion,"93"},
 }
}

// RepositoryTable renders the same columns as the Python baseline.
// Hyperlinks are emitted only for safe GitHub comparison URLs.
func RepositoryTable(rows []Row,color,hyperlinks bool)string{
 labels:=[]string{"REPOSITORY","RELEASE","BRANCH","AHEAD","BEHIND","OPEN PRs","RELEASED","STATUS","SOURCE","AGE(d)","NEXT"}
 widths:=make([]int,len(labels))
 for i,label:=range labels{widths[i]=len(label)}
 for _,r:=range rows{
  for i,c:=range repositoryCells(r){widths[i]=max(widths[i],utf8.RuneCountInString(safeText(c.value)))}
 }
 numeric:=func(i int)bool{return i>=3&&i<=5}
 header:=make([]string,len(labels))
 for i,label:=range labels{header[i]=pad(label,widths[i],numeric(i))}
 line:=strings.Join(header,"  ")
 var b strings.Builder
 fmt.Fprintln(&b,paint(line,"1",color))
 fmt.Fprintln(&b,paint(strings.Repeat("─",utf8.RuneCountInString(line)),"2",color))
 for _,r:=range rows{
  cells:=make([]string,len(labels))
  for i,c:=range repositoryCells(r){
   value:=pad(safeText(c.value),widths[i],numeric(i))
   if c.shade!=""{value=paint(value,c.shade,color)}
   if i==0&&hyperlinks&&strings.HasPrefix(r.URL,"https://github.com/")&&safeText(r.URL)==r.URL{
    value="\x1b]8;;"+r.URL+"\x1b\\"+value+"\x1b]8;;\x1b\\"
   }
   cells[i]=value
  }
  fmt.Fprintln(&b,strings.TrimRight(strings.Join(cells,"  ")," "))
 }
 return b.String()
}
