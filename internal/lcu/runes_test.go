package lcu

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"leaguepingo/internal/apperrors"
)

var guideRunes = []int{8229, 8226, 8210, 8237, 8444, 8451, 5008, 5008, 5001}

func TestParseRunePage(t *testing.T) {
	page, err := ParseRunePage(guideRunes)
	if err != nil || page.PrimaryStyleID != 8200 || page.SubStyleID != 8400 || !slices.Equal(page.SelectedPerkIDs[:], guideRunes) {
		t.Fatal(page, err)
	}
	c := briefClient(t, func(w http.ResponseWriter, r *http.Request) { t.Error("invalid runes reached the client") })
	for _, ids := range [][]int{
		guideRunes[:8],
		{8229, 8226, 8210, 8237, 8224, 8234, 5008, 5008, 5001},
		{8229, 8226, 8210, 8237, 8444, 8444, 5008, 5008, 5001},
		{8229, 8226, 8210, 8237, 8444, 8234, 5008, 5008, 5001},
		{8229, 8226, 8210, 8237, 8437, 8451, 5008, 5008, 5001},
		{8224, 8226, 8210, 8237, 8444, 8451, 5008, 5008, 5001},
		{8112, 8226, 8210, 8237, 8444, 8451, 5008, 5008, 5001},
		{0, 8226, 8210, 8237, 8444, 8451, 5008, 5008, 5001},
		{8229, 8226, 8210, 8237, 8444, 8451, 5008, 5008, 5014},
	} {
		if _, err := c.ApplyGuideRunes(t.Context(), "阿狸", ids, func() bool { return true }); apperrors.CodeOf(err) != apperrors.InvalidRunes {
			t.Fatalf("accepted %v: %v", ids, err)
		}
	}
}

func TestGuideRunePageRequests(t *testing.T) {
	const personal = `{"id":1,"name":"我的符文","isEditable":true,"isDeletable":true}`
	const reserved = `{"id":2,"name":"LeaguePingo · 阿狸","isEditable":true,"isDeletable":true}`
	const locked = `{"id":3,"name":"LeaguePingo","isEditable":true,"isDeletable":false}`
	const normal = "[" + personal + "," + locked + "]"
	const existing = "[" + personal + "," + reserved + "]"
	const created = `[{"id":9,"name":"LeaguePingo · 加里奥","isEditable":true,"isDeletable":true}]`
	type step struct {
		method, path string
		status       int
		response     string
	}
	pages := func(s string) step { return step{"GET", pagesPath, 200, s} }
	space := step{"GET", inventoryPath, 200, `{"ownedPageCount":3}`}
	full := step{"GET", inventoryPath, 200, `{"ownedPageCount":2}`}
	post := step{"POST", pagesPath, 201, `{"id":9}`}
	put := func(code int) step { return step{"PUT", pagesPath + "/2", code, ""} }
	remove := step{"DELETE", pagesPath + "/2", 204, ""}
	selectPage := step{"PUT", currentPagePath, 204, ""}
	for _, tc := range []struct {
		name     string
		steps    []step
		selected string
		failure  apperrors.Code
	}{
		{"create", []step{pages(normal), space, post, selectPage}, "9", ""},
		{"no body", []step{pages(normal), space, {"POST", pagesPath, 204, ""}, pages(created), selectPage}, "9", ""},
		{"reuse", []step{pages(existing), put(204), selectPage}, "2", ""},
		{"unsupported", []step{pages(existing), put(405), pages(existing), remove, post, selectPage}, "9", ""},
		{"not found", []step{pages(existing), put(404), pages(existing), remove, post, selectPage}, "9", ""},
		{"renamed", []step{pages(existing), put(405), pages(strings.Replace(existing, "LeaguePingo", "自定义", 1))}, "", apperrors.StaleData},
		{"full", []step{pages(normal), full}, "", apperrors.RunePagesFull},
		{"other failure", []step{pages(existing), put(500)}, "", apperrors.ServiceBusy},
		{"switch failed", []step{pages(normal), space, post, {"PUT", currentPagePath, 403, ""}}, "9", apperrors.RunePageNotSelected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := 0
			c := briefClient(t, func(w http.ResponseWriter, r *http.Request) {
				if n >= len(tc.steps) {
					t.Error("unexpected request")
					w.WriteHeader(400)
					return
				}
				want := tc.steps[n]
				n++
				if r.Method != want.method || r.URL.RequestURI() != want.path {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				if want.path == currentPagePath {
					b, _ := io.ReadAll(r.Body)
					if string(b) != tc.selected {
						t.Error("wrong current page", string(b))
					}
				} else if r.Method == "POST" || r.Method == "PUT" {
					var page struct {
						RunePageSpec
						Name    string
						Current bool
					}
					if json.NewDecoder(r.Body).Decode(&page) != nil || !page.Current || page.Name != "LeaguePingo · 加里奥" ||
						page.PrimaryStyleID != 8200 || page.SubStyleID != 8400 || !slices.Equal(page.SelectedPerkIDs[:], guideRunes) {
						t.Error("wrong page", page)
					}
				}
				w.WriteHeader(want.status)
				fmt.Fprint(w, want.response)
			})
			name, err := c.ApplyGuideRunes(t.Context(), "加里奥", guideRunes, func() bool { return true })
			c.HTTP.CloseIdleConnections()
			if n != len(tc.steps) || (tc.failure == "" && err != nil) || (tc.failure != "" && apperrors.CodeOf(err) != tc.failure) {
				t.Fatal(n, name, err)
			}
			if tc.selected != "" && name != "LeaguePingo · 加里奥" {
				t.Error("missing saved page name")
			}
		})
	}
}

func TestRuneRequestTimeoutAndEndpoints(t *testing.T) {
	c := briefClient(t, func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	ctx, cancel := context.WithTimeout(t.Context(), 80*time.Millisecond)
	defer cancel()
	if _, err := c.ApplyGuideRunes(ctx, "阿狸", guideRunes, func() bool { return true }); apperrors.CodeOf(err) != apperrors.RequestTimeout {
		t.Fatal(err)
	}
	for _, suffix := range []string{"0", "-1", "1/2", "1?x", "abc", "+1"} {
		if runeEndpoint("DELETE", pagesPath+"/"+suffix) {
			t.Error(suffix)
		}
	}
}

func TestReadActiveRunePage(t *testing.T) {
	for _, key := range []int{8229, 8226} {
		c := briefClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.URL.Path != currentPagePath {
				t.Error(r.URL.Path)
			}
			fmt.Fprintf(w, `{"primaryStyleId":8200,"subStyleId":8400,"selectedPerkIds":[%d]}`, key)
		})
		page, err := c.CurrentRunes(t.Context())
		if key == 8229 && (err != nil || page.KeystoneID != key) || key == 8226 && page != nil {
			t.Fatal(page, err)
		}
	}
}
