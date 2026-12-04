package github

import (
 "context"
 "errors"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "reflect"
 "testing"
 "time"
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

func TestNewClient(t *testing.T){
 env:=func(m map[string]string)func(string)string{return func(k string)string{return m[k]}}
 var got []string
 run:=func(_ context.Context,args ...string)([]byte,error){got=args;return []byte("tok\n"),nil}
 c:=newClient(run,env(map[string]string{"GH_HOST":"ghe.example.com"}))
 if c.Token!="tok"||c.BaseURL!="https://ghe.example.com/api/v3"||c.HTTP==nil||!reflect.DeepEqual(got,[]string{"auth","token","--hostname","ghe.example.com"}){t.Fatal(c,got)}
 c=newClient(run,env(map[string]string{"GH_HOST":"GitHub.com"}))
 if c.BaseURL!="https://api.github.com"{t.Fatal(c.BaseURL)}
 c=newClient(run,env(map[string]string{"GIT_UNRELEASED_API_URL":"http://127.0.0.1:1/"}))
 if c.BaseURL!="http://127.0.0.1:1"||!reflect.DeepEqual(got,[]string{"auth","token"}){t.Fatal(c.BaseURL,got)}
 for _,fail:=range []Runner{
  func(context.Context,...string)([]byte,error){return nil,errors.New("not logged in")},
  func(context.Context,...string)([]byte,error){return []byte(" \n"),nil},
 }{
  if c:=newClient(fail,env(nil));c.Token!=""||c.HTTP!=nil||c.Run==nil{t.Fatal(c)}
 }
 t.Setenv("PATH",t.TempDir())
 if c:=New();c.Token!=""{t.Fatal("token without gh")}
}

func TestHTTP(t *testing.T){
 var srv *httptest.Server
 srv=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!="Bearer tok"||r.Header.Get("Accept")!="application/vnd.github+json"||r.Header.Get("X-GitHub-Api-Version")==""{w.WriteHeader(401);return}
  switch r.URL.Path {
  case "/user":fmt.Fprint(w,`{"login":"demo"}`)
  case "/items":
   if r.URL.Query().Get("page")=="2"{fmt.Fprint(w,`[2]`);return}
   w.Header().Set("Link",`<`+srv.URL+`/items?page=2>; rel="next", <`+srv.URL+`/items?page=2>; rel="last"`)
   fmt.Fprint(w,`[1]`)
  case "/missing":w.WriteHeader(404);fmt.Fprint(w,`{"message":"Not Found"}`)
  case "/teapot":w.WriteHeader(418);fmt.Fprint(w,`nope`)
  case "/short":w.Header().Set("Content-Length","100");fmt.Fprint(w,`{`)
  case "/slow":<-r.Context().Done()
  }
 }))
 defer srv.Close()
 c:=Client{HTTP:srv.Client(),BaseURL:srv.URL,Token:"tok",Run:func(context.Context,...string)([]byte,error){t.Fatal("gh spawned");return nil,nil}}
 ctx:=context.Background()
 var user map[string]string
 if err:=c.API(ctx,"user",false,&user);err!=nil||user["login"]!="demo"{t.Fatal(user,err)}
 var pages [][]int
 if err:=c.API(ctx,"items",true,&pages);err!=nil||!reflect.DeepEqual(pages,[][]int{{1},{2}}){t.Fatal(pages,err)}
 var one []int
 if err:=c.API(ctx,"items",false,&one);err!=nil||!reflect.DeepEqual(one,[]int{1}){t.Fatal(one,err)}
 var out any
 for endpoint,want:=range map[string]string{"missing":"gh: Not Found (HTTP 404)","teapot":"gh: I'm a teapot (HTTP 418)"}{
  if err:=c.API(ctx,endpoint,false,&out);err==nil||err.Error()!=want{t.Fatal(endpoint,err)}
 }
 if err:=c.API(ctx,"short",false,&out);err==nil{t.Fatal("short body")}
 if err:=(Client{HTTP:srv.Client(),BaseURL:"http://bad\x7f",Token:"tok"}).API(ctx,"user",false,&out);err==nil{t.Fatal("bad url")}
 cctx,cancel:=context.WithTimeout(ctx,20*time.Millisecond)
 defer cancel()
 if err:=c.API(cctx,"slow",false,&out);!errors.Is(err,context.DeadlineExceeded){t.Fatal(err)}
 closed:=httptest.NewServer(http.NotFoundHandler());closed.Close()
 if err:=(Client{HTTP:closed.Client(),BaseURL:closed.URL,Token:"tok"}).API(ctx,"user",false,&out);err==nil||errors.Is(err,context.DeadlineExceeded){t.Fatal(err)}
}

func TestNextLink(t *testing.T){
 for header,want:=range map[string]string{"":"",`<https://x/a?page=3>; rel="next"`:"https://x/a?page=3",`<https://x/p>; rel="prev", <https://x/n>; rel="next"`:"https://x/n",`<https://x/l>; rel="last"`:"",`garbage`:""}{
  if got:=nextLink(header);got!=want{t.Fatal(header,got)}
 }
}
