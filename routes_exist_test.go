package pawpado

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Every hand-written method calls a route Pawpado really serves. The spec
// (frontend/openapi.json) is made from the route handlers by scripts/apigen.sh, so a
// method pointing at a route that moved or never existed fails here instead of
// 404ing for a customer. Client.API is made from the spec itself, so it is skipped.
func TestEveryMethodCallsARouteInTheSpec(t *testing.T) {
	raw, err := os.ReadFile("../../frontend/openapi.json")
	if os.IsNotExist(err) {
		t.Skip("no frontend/openapi.json beside this SDK (a public mirror of sdk/go)")
	}
	if err != nil {
		t.Fatalf("read spec: %v", err)
	}
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse spec: %v", err)
	}
	param := regexp.MustCompile(`\{[^}]+\}`)
	routes := map[string]bool{}
	for path, ops := range spec.Paths {
		for method := range ops {
			routes[strings.ToUpper(method)+" "+param.ReplaceAllString(path, "{}")] = true
		}
	}

	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c, err := NewClient(ClientOptions{APIKey: "paw_live_x", BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	// One call per hand-written method, with inputs the client accepts; a method
	// missing here fails the completeness check below.
	fortyFive := 45
	cases := map[string]func() error{
		"Sessions.Start":        func() error { _, err := c.Sessions.Start(ctx, ""); return err },
		"Sessions.Stop":         func() error { _, err := c.Sessions.Stop(ctx, &StopInput{Force: true}, ""); return err },
		"Sessions.Poll":         func() error { _, err := c.Sessions.Poll(ctx, ""); return err },
		"Sessions.Pair":         func() error { _, err := c.Sessions.Pair(ctx, &PairInput{PIN: "1234"}, ""); return err },
		"Sessions.Connect":      func() error { _, err := c.Sessions.Connect(ctx, ""); return err },
		"Sessions.TailscaleKey": func() error { _, err := c.Sessions.TailscaleKey(ctx, ""); return err },
		"Credits.Me":            func() error { _, err := c.Credits.Me(ctx, ""); return err },
		"Credits.Topup":         func() error { _, err := c.Credits.Topup(ctx, &TopupInput{AmountIDR: 100000}, ""); return err },
		"Billing.Storage":       func() error { _, err := c.Billing.Storage(ctx, ""); return err },
		"Billing.ResizeStorage": func() error {
			_, err := c.Billing.ResizeStorage(ctx, &StorageResizeInput{StorageGB: 300}, "")
			return err
		},
		"Settings.Get": func() error { _, err := c.Settings.Get(ctx, ""); return err },
		"Settings.Update": func() error {
			_, err := c.Settings.Update(ctx, &SettingsPatch{IdleAutoStopMinutes: &fortyFive}, "")
			return err
		},
		"Account.Delete": func() error { _, err := c.Account.Delete(ctx, ""); return err },
		"Health":         func() error { _, err := c.Health(ctx); return err },
	}

	// Every exported method of every namespace field (and of the client), except API.
	var methods []string
	cv := reflect.ValueOf(c)
	for i := 0; i < cv.NumMethod(); i++ {
		methods = append(methods, cv.Type().Method(i).Name)
	}
	ce := cv.Elem()
	for i := 0; i < ce.NumField(); i++ {
		f := ce.Type().Field(i)
		if !f.IsExported() || f.Name == "API" || f.Type.Kind() != reflect.Ptr || !strings.HasSuffix(f.Type.Elem().Name(), "Resource") {
			continue
		}
		for j := 0; j < ce.Field(i).NumMethod(); j++ {
			methods = append(methods, f.Name+"."+ce.Field(i).Type().Method(j).Name)
		}
	}
	var have []string
	for name := range cases {
		have = append(have, name)
	}
	sort.Strings(methods)
	sort.Strings(have)
	if !reflect.DeepEqual(methods, have) {
		t.Fatalf("hand-written methods %v, checked %v", methods, have)
	}

	var missing []string
	for _, name := range have {
		calls = calls[:0]
		if err := cases[name](); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if len(calls) != 1 {
			t.Errorf("%s made %d requests", name, len(calls))
			continue
		}
		if !routes[calls[0]] {
			missing = append(missing, name+": "+calls[0])
		}
	}
	if len(missing) > 0 {
		t.Fatalf("methods calling routes Pawpado does not serve:\n%s", strings.Join(missing, "\n"))
	}
}
