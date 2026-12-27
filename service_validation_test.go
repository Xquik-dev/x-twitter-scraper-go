// Copyright the Xquik contributors.
// SPDX-License-Identifier: Apache-2.0

package xtwitterscraper_test

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/Xquik-dev/x-twitter-scraper-go"
	"github.com/Xquik-dev/x-twitter-scraper-go/option"
)

func TestEveryServiceValidatesPathParameters(t *testing.T) {
	client := xtwitterscraper.NewClient(
		option.WithBaseURL("https://api.example.test/v1/"),
		option.WithQuery("keep", "value"),
		option.WithResponseBodyInto(nil),
	)
	checked := validateServiceMethods(t, reflect.ValueOf(&client).Elem(), "Client")
	if checked < 60 {
		t.Fatalf("validated %d methods, want at least 60", checked)
	}
}

func validateServiceMethods(t *testing.T, service reflect.Value, path string) int {
	t.Helper()

	checked := 0
	for fieldIndex := 0; fieldIndex < service.NumField(); fieldIndex++ {
		field := service.Field(fieldIndex)
		fieldInfo := service.Type().Field(fieldIndex)
		if !fieldInfo.IsExported() || !strings.HasSuffix(field.Type().Name(), "Service") {
			continue
		}

		methods := field.Addr()
		for methodIndex := 0; methodIndex < methods.NumMethod(); methodIndex++ {
			method := methods.Method(methodIndex)
			args, ids := serviceMethodArguments(method.Type())
			if len(ids) == 0 {
				continue
			}
			checked++
			t.Run(path+"."+fieldInfo.Name+"."+methods.Type().Method(methodIndex).Name, func(t *testing.T) {
				checkServicePath(t, method, args, ids)
			})
		}

		checked += validateServiceMethods(t, field, path+"."+fieldInfo.Name)
	}
	return checked
}

func serviceMethodArguments(method reflect.Type) (args, ids []reflect.Value) {
	for index := range method.NumIn() {
		typ := method.In(index)
		arg := reflect.New(typ).Elem()
		switch {
		case typ == reflect.TypeFor[context.Context]():
			arg.Set(reflect.ValueOf(context.Background()))
		case typ.Kind() == reflect.String:
			ids = append(ids, arg)
		case typ == reflect.TypeFor[xtwitterscraper.SupportTicketReplyParams]():
			arg.Set(reflect.ValueOf(xtwitterscraper.SupportTicketReplyParams{Body: xtwitterscraper.String("test")}))
		case typ.Kind() == reflect.Struct:
			for i := range typ.NumField() {
				if typ.Field(i).Tag.Get("path") != "" {
					ids = append(ids, arg.Field(i))
				}
			}
		}
		args = append(args, arg)
	}
	return args, ids
}

func checkServicePath(t *testing.T, method reflect.Value, args, ids []reflect.Value) {
	t.Helper()
	var requests []string
	doer := testHTTPDoer(func(req *http.Request) (*http.Response, error) {
		if !strings.HasPrefix(req.URL.EscapedPath(), "/v1/") || req.URL.Query().Get("keep") != "value" || req.URL.Fragment != "" {
			t.Errorf("URL = %q", req.URL)
		}
		requests = append(requests, req.URL.String())
		return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
	})
	args[len(args)-1] = reflect.ValueOf([]option.RequestOption{option.WithHTTPClient(doer)})
	call := func() error {
		requests = nil
		results := method.CallSlice(args)
		err, _ := results[len(results)-1].Interface().(error)
		return err
	}

	for i, id := range ids {
		id.SetString(fmt.Sprintf("path-id-%d", i))
	}
	if err := call(); err != nil || len(requests) != 1 {
		t.Fatalf("error = %v, requests = %v", err, requests)
	}
	base := requests[0]
	for _, id := range ids {
		original := id.String()
		for _, invalid := range []string{"", ".", ".."} {
			id.SetString(invalid)
			err := call()
			if err == nil || len(requests) != 0 || (invalid == "" && !strings.Contains(err.Error(), "missing required")) {
				t.Fatalf("id = %q, error = %v, requests = %v", invalid, err, requests)
			}
		}

		id.SetString("../a/b?x=1#frag%2F%2e%2e")
		want := strings.Replace(base, "/"+original, "/..%2Fa%2Fb%3Fx=1%23frag%252F%252e%252e", 1)
		if err := call(); err != nil || want == base || len(requests) != 1 || requests[0] != want {
			t.Fatalf("error = %v, requests = %v, want %q", err, requests, want)
		}
		id.SetString(original)
	}
}
