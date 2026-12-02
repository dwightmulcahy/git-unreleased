package cli

import (
 "strings"
 "testing"
)

func TestClassificationTable(t *testing.T){
 rows:=[]Row{{Repo:"alpha",Classification:map[string]int{"feature":2}}, {Repo:"beta\n",Classification:map[string]int{"fix":1}}}
 got:=ClassificationTable(rows,false)
 want:="REPOSITORY  FEAT  FIX  TOTAL\n────────────────────────────\nalpha          2    ·      2\nbeta\\n         ·    1      1\n────────────────────────────\nTOTAL          2    1      3\n"
 if got!=want{t.Fatalf("got %q want %q",got,want)}
 colored:=ClassificationTable(rows,true)
 if !strings.Contains(colored,"\x1b[92m")||!strings.Contains(colored,"\x1b[2m"){t.Fatal(colored)}
 if strings.Contains(ClassificationTable(nil,false),"FEAT"){t.Fatal("unused column")}
 if safeText("a\x1b")!="a\\x1b"{t.Fatal(safeText("a\x1b"))}
}
