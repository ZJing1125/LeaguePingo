package candidateupdate

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func gzipBytes(t *testing.T, data []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	z := gzip.NewWriter(&out)
	if _, err := z.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}
func TestBlockMapShapeCoverageAndExpansionBudgets(t *testing.T) {
	f := makeFixtures(t)
	raw, err := os.ReadFile(f.nextMap)
	if err != nil {
		t.Fatal(err)
	}
	z, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := io.ReadAll(z)
	z.Close()
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(map[string]any){
		func(m map[string]any) { m["version"] = "3" }, func(m map[string]any) { m["extra"] = true }, func(m map[string]any) { m["files"] = nil },
		func(m map[string]any) { m["files"].([]any)[0].(map[string]any)["offset"] = 1 },
		func(m map[string]any) { row := m["files"].([]any)[0].(map[string]any); row["name"] = "../file" },
		func(m map[string]any) { row := m["files"].([]any)[0].(map[string]any); row["sizes"].([]any)[0] = 0 },
		func(m map[string]any) {
			row := m["files"].([]any)[0].(map[string]any)
			row["checksums"].([]any)[0] = "not a digest"
		},
	} {
		var m map[string]any
		if json.Unmarshal(decoded, &m) != nil {
			t.Fatal("bad fixture")
		}
		change(m)
		data, _ := json.Marshal(m)
		if _, err := parseMap(gzipBytes(t, data), f.next.Artifact.Bytes); err == nil {
			t.Fatal("invalid map accepted")
		}
	}
	duplicate := strings.Replace(string(decoded), `"version":"2"`, `"version":"2","version":"2"`, 1)
	if _, err := parseMap(gzipBytes(t, []byte(duplicate)), f.next.Artifact.Bytes); err == nil {
		t.Fatal("duplicate map field accepted")
	}
	if _, err := parseMap(gzipBytes(t, bytes.Repeat([]byte(" "), int(MaxMapJSON+1))), f.next.Artifact.Bytes); err == nil {
		t.Fatal("expansion budget bypass")
	}
	if _, err := parseMap(make([]byte, MaxMapBytes+1), f.next.Artifact.Bytes); err == nil {
		t.Fatal("compressed budget bypass")
	}
	if _, err := parseMap(raw, f.next.Artifact.Bytes+1); err == nil {
		t.Fatal("coverage mismatch accepted")
	}
}
