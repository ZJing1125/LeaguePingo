package main

import (
	"reflect"
	"testing"

	"leaguepingo/internal/appcore"
)

func TestSharedAppInfoPreservesDesktopContract(t *testing.T) {
	desktop := reflect.TypeOf(AppInfo{})
	shared := reflect.TypeOf(appcore.AppInfo{})
	if desktop.NumField() != shared.NumField() {
		t.Fatal("AppInfo field inventory changed")
	}
	for i := 0; i < desktop.NumField(); i++ {
		a, b := desktop.Field(i), shared.Field(i)
		if a.Name != b.Name || a.Type != b.Type || a.Tag != b.Tag {
			t.Fatalf("AppInfo field %d differs", i)
		}
	}
}
