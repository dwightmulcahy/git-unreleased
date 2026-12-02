package github

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestRepositories(t *testing.T) {
	for _, tc := range []struct {
		name, owner, user, pages string
		failUser, failPages, wantErr bool
		want []string
	}{
		{name:"default", user:`{"login":"Alice"}`, pages:`[[{"name":"one","owner":{"login":"alice"}},{"name":"foreign","owner":{"login":"bob"}}],[{"name":"two","owner":{"login":"ALICE"}}]]`, want:[]string{"one","two"}},
		{name:"explicit", owner:"Bob", pages:`[[{"name":"foreign","owner":{"login":"alice"}}]]`, want:[]string{}},
		{name:"user failure", failUser:true, wantErr:true},
		{name:"missing login", user:`{}`, wantErr:true},
		{name:"page failure", owner:"Alice", failPages:true, wantErr:true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := Client{Run:func(_ context.Context, args ...string)([]byte,error){
				switch args[1] {
				case "user":
					if tc.owner != "" { t.Fatal("unexpected user lookup") }
					if tc.failUser { return nil,errors.New("user failed") }
					return []byte(tc.user),nil
				case "user/repos?affiliation=owner&per_page=100":
					if !reflect.DeepEqual(args[2:], []string{"--paginate","--slurp"}) { t.Fatalf("args: %v",args) }
					if tc.failPages { return nil,errors.New("pages failed") }
					return []byte(tc.pages),nil
				default:
					t.Fatalf("unexpected args: %v",args)
					return nil,nil
				}
			}}
			got,err := c.Repositories(context.Background(),tc.owner)
			if (err != nil) != tc.wantErr { t.Fatalf("error: %v",err) }
			if tc.wantErr { return }
			names:=make([]string,0)
			for _,repo:=range got { names=append(names,repo.Name) }
			if !reflect.DeepEqual(names,tc.want) { t.Fatalf("got %v want %v",names,tc.want) }
		})
	}
}
