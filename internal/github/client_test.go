package github

import (
 "context"
 "errors"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

func TestAPI(t *testing.T) {
 for _, paginated := range []bool{false,true} {
  c := Client{Run:func(ctx context.Context,args ...string)([]byte,error){
   want:=[]string{"api","user"}
   if paginated {want=append(want,"--paginate","--slurp")}
   if !reflect.DeepEqual(args,want){t.Fatal(args)}
   if _,ok:=ctx.Deadline();!ok{t.Fatal("missing deadline")}
   return []byte(`{"login":"demo"}`),nil
  }}
  var out map[string]string
  if err:=c.API(context.Background(),"user",paginated,&out);err!=nil||out["login"]!="demo"{t.Fatal(out,err)}
 }
 for _, tc:=range []struct{data string; err error}{{"invalid",nil},{"",errors.New("HTTP 404")}}{
  c:=Client{Run:func(context.Context,...string)([]byte,error){return []byte(tc.data),tc.err}}
  var out any
  if c.API(context.Background(),"user",false,&out)==nil{t.Fatal("expected error")}
 }
}

func TestCommand(t *testing.T){
 dir:=t.TempDir()
 t.Setenv("PATH",dir)
 c:=New()
 var out map[string]string
 if err:=c.API(context.Background(),"user",false,&out);err==nil{t.Fatal("missing executable")}
 path:=filepath.Join(dir,"gh")
 for _,tc:=range []struct{script string; want string}{
  {"#!/bin/sh\nprintf '{\"login\":\"demo\"}'\n",""},
  {"#!/bin/sh\nprintf 'HTTP 404\\n' >&2\nexit 1\n","HTTP 404"},
 }{
  if err:=os.WriteFile(path,[]byte(tc.script),0700);err!=nil{t.Fatal(err)}
  err:=c.API(context.Background(),"user",false,&out)
  if tc.want=="" {if err!=nil||out["login"]!="demo"{t.Fatal(out,err)}} else if err==nil||err.Error()!=tc.want{t.Fatal(err)}
 }
 ctx,cancel:=context.WithCancel(context.Background())
 cancel()
 if _,err:=command(ctx,"api","user");!errors.Is(err,context.Canceled){t.Fatal(err)}
}
