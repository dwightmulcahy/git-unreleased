package cli

import (
 "fmt"
 "strconv"
 "strings"
 "unicode"
 "unicode/utf8"
)

func safeText(s string) string {
 var b strings.Builder
 for _,r:=range s {
  if unicode.IsPrint(r){b.WriteRune(r)}else{q:=strconv.QuoteRuneToASCII(r);b.WriteString(q[1:len(q)-1])}
 }
 return b.String()
}

func paint(s,code string,color bool)string{
 if !color{return s}
 return "\x1b["+code+"m"+s+"\x1b[0m"
}

func pad(s string,width int,right bool)string{
 spaces:=strings.Repeat(" ",max(0,width-utf8.RuneCountInString(s)))
 if right{return spaces+s}
 return s+spaces
}

// ClassificationTable preserves category order and hides unused columns.
func ClassificationTable(rows []Row,color bool)string{
 categories:=[]struct{key,label,shade string}{
 {"breaking","BREAK","91"},{"feature","FEAT","92"},{"fix","FIX","93"},{"dependency","DEPS","96"},{"refactor","REFAC","96"},{"build","BUILD","96"},{"ci","CI","96"},{"test","TEST","96"},{"docs","DOCS","96"},{"chore","CHORE","2"},{"style","STYLE","2"},{"other","OTHER","2"},
 }
 totals:=map[string]int{}
 nameWidth,total:=len("REPOSITORY"),0
 for _,r:=range rows{
  nameWidth=max(nameWidth,utf8.RuneCountInString(safeText(r.Repo)))
  for _,c:=range categories{totals[c.key]+=r.Classification[c.key];total+=r.Classification[c.key]}
 }
 active:=categories[:0]
 widths:=map[string]int{}
 for _,c:=range categories{
  if totals[c.key]>0{active=append(active,c);widths[c.key]=max(len(c.label),len(strconv.Itoa(totals[c.key])))}
 }
 totalWidth:=max(len("TOTAL"),len(strconv.Itoa(total)))
 header:=[]string{pad("REPOSITORY",nameWidth,false)}
 for _,c:=range active{header=append(header,pad(c.label,widths[c.key],true))}
 header=append(header,pad("TOTAL",totalWidth,true))
 line:=strings.Join(header,"  ")
 rule:=strings.Repeat("─",utf8.RuneCountInString(line))
 var b strings.Builder
 fmt.Fprintln(&b,paint(line,"1",color))
 fmt.Fprintln(&b,paint(rule,"2",color))
 for _,r:=range rows{
  cells:=[]string{paint(pad(safeText(r.Repo),nameWidth,false),"96",color)}
  sum:=0
  for _,c:=range active{
   n:=r.Classification[c.key];sum+=n
   value,shade:=strconv.Itoa(n),c.shade
   if n==0{value,shade="·","2"}
   cells=append(cells,paint(pad(value,widths[c.key],true),shade,color))
  }
  cells=append(cells,paint(pad(strconv.Itoa(sum),totalWidth,true),"1",color))
  fmt.Fprintln(&b,strings.Join(cells,"  "))
 }
 fmt.Fprintln(&b,paint(rule,"2",color))
 cells:=[]string{pad("TOTAL",nameWidth,false)}
 for _,c:=range active{cells=append(cells,pad(strconv.Itoa(totals[c.key]),widths[c.key],true))}
 cells=append(cells,pad(strconv.Itoa(total),totalWidth,true))
 fmt.Fprintln(&b,paint(strings.Join(cells,"  "),"1",color))
 return b.String()
}
