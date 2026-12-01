package github

import (
 "context"
 "encoding/json"
 "fmt"
 "os/exec"
 "strings"
 "time"
)

// Runner permits deterministic API fixtures without real credentials.
type Runner func(context.Context, ...string) ([]byte, error)

type Client struct { Run Runner }

func command(ctx context.Context, args ...string) ([]byte, error) {
 cmd := exec.CommandContext(ctx, "gh", args...)
 var stderr strings.Builder
 cmd.Stderr = &stderr
 data, err := cmd.Output()
 if ctx.Err() != nil { return nil, ctx.Err() }
 if err != nil {
  if msg := strings.TrimSpace(stderr.String()); msg != "" { return nil, fmt.Errorf("%s", msg) }
  return nil, err
 }
 return data, nil
}

func New() Client { return Client{Run: command} }

func (c Client) API(ctx context.Context, endpoint string, paginated bool, out any) error {
 ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
 defer cancel()
 args := []string{"api", endpoint}
 if paginated { args = append(args, "--paginate", "--slurp") }
 data, err := c.Run(ctx, args...)
 if err != nil { return err }
 return json.Unmarshal(data, out)
}
