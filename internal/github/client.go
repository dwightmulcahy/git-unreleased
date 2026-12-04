package github

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "os/exec"
 "strings"
 "time"
)

// Runner permits deterministic API fixtures without real credentials.
type Runner func(context.Context, ...string) ([]byte, error)

// Client talks to the GitHub REST API. With a Token (read once from
// `gh auth token`) requests go straight over HTTP and reuse connections;
// without one every call falls back to spawning `gh api` through Run.
type Client struct {
 Run Runner
 HTTP *http.Client
 BaseURL, Token string
}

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

// apiBase mirrors gh: GH_HOST selects a GitHub Enterprise Server; the
// GIT_UNRELEASED_API_URL override exists for tests and unusual setups.
func apiBase(getenv func(string) string) string {
 if u := strings.TrimRight(getenv("GIT_UNRELEASED_API_URL"), "/"); u != "" { return u }
 if h := getenv("GH_HOST"); h != "" && !strings.EqualFold(h, "github.com") { return "https://" + h + "/api/v3" }
 return "https://api.github.com"
}

func newClient(run Runner, getenv func(string) string) Client {
 c := Client{Run: run}
 ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
 defer cancel()
 args := []string{"auth", "token"}
 if h := getenv("GH_HOST"); h != "" { args = append(args, "--hostname", h) }
 out, err := run(ctx, args...)
 if token := strings.TrimSpace(string(out)); err == nil && token != "" {
  transport := http.DefaultTransport.(*http.Transport).Clone()
  transport.MaxIdleConnsPerHost = 64
  c.HTTP, c.BaseURL, c.Token = &http.Client{Transport: transport}, apiBase(getenv), token
 }
 return c
}

func New() Client { return newClient(command, os.Getenv) }

func (c Client) API(ctx context.Context, endpoint string, paginated bool, out any) error {
 ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
 defer cancel()
 var data []byte
 var err error
 if c.Token != "" {
  data, err = c.fetch(ctx, endpoint, paginated)
 } else {
  args := []string{"api", endpoint}
  if paginated { args = append(args, "--paginate", "--slurp") }
  data, err = c.Run(ctx, args...)
 }
 if err != nil { return err }
 return json.Unmarshal(data, out)
}

// fetch returns one response body, or with paginated every page (following
// Link rel="next") wrapped in a JSON array, like `gh api --paginate --slurp`.
func (c Client) fetch(ctx context.Context, endpoint string, paginated bool) ([]byte, error) {
 var pages []json.RawMessage
 for next := c.BaseURL + "/" + endpoint; next != ""; {
  body, link, err := c.get(ctx, next)
  if err != nil { return nil, err }
  if !paginated { return body, nil }
  pages, next = append(pages, body), nextLink(link)
 }
 return json.Marshal(pages)
}

func (c Client) get(ctx context.Context, url string) ([]byte, string, error) {
 req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
 if err != nil { return nil, "", err }
 req.Header.Set("Accept", "application/vnd.github+json")
 req.Header.Set("Authorization", "Bearer "+c.Token)
 req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
 resp, err := c.HTTP.Do(req)
 if err != nil {
  if ctx.Err() != nil { return nil, "", ctx.Err() }
  return nil, "", err
 }
 defer resp.Body.Close()
 body, err := io.ReadAll(resp.Body)
 if err != nil { return nil, "", err }
 if resp.StatusCode < 200 || resp.StatusCode > 299 {
  var e struct { Message string `json:"message"` }
  if json.Unmarshal(body, &e) != nil || e.Message == "" { e.Message = http.StatusText(resp.StatusCode) }
  return nil, "", fmt.Errorf("gh: %s (HTTP %d)", e.Message, resp.StatusCode)
 }
 return body, resp.Header.Get("Link"), nil
}

func nextLink(header string) string {
 for _, part := range strings.Split(header, ",") {
  url, params, ok := strings.Cut(strings.TrimSpace(part), ";")
  if ok && strings.Contains(params, `rel="next"`) { return strings.Trim(strings.TrimSpace(url), "<>") }
 }
 return ""
}
