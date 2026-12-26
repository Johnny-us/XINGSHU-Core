// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func mustReject(t *testing.T, code string, f func()) {
	t.Helper()
	r := try(func() out { f(); return out{} })
	if r["ok"] != false || r["code"] != code {
		t.Fatalf("expected %s, got %v", code, r)
	}
}
func TestReviewSurface(t *testing.T) {
	for _, key := range []string{"inspect", "discover", "init", "channel", "status", "rules", "entry"} {
		r := out{"code": "DENIED", "ok": false}
		remind(key, r)
		if r["code"] != "DENIED" || r["review_prompt"] == "" || r["review_prompt"] == nil {
			t.Fatal(key, r)
		}
	}
	r := out{}
	remind("version", r)
	if len(r) != 0 {
		t.Fatal(r)
	}
}
func TestPrivateSyntax(t *testing.T) {
	for _, s := range []string{"", " ", "a\x00b", "\u202E新名", strings.Repeat("中", 2731), string([]byte{0xff})} {
		if acceptable(s) {
			t.Fatal(len(s))
		}
	}
	if !acceptable(strings.Repeat("a", 8192)) || !acceptable("例句\n第二行") {
		t.Fatal("plain text")
	}
	for _, s := range []string{"../a", "x.y", "-a", "a_1", "a/b", "a b", "A", "3", strings.Repeat("a", 49)} {
		if validKey.MatchString(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"", "dir", "/", "/a//b", "/a/../b", "/tmp/\nq"} {
		mustReject(t, "PATH", func() { explicit(s) })
	}
}
func TestArchiveRoundTrip(t *testing.T) {
	obj := map[string]string{"scope": "local", "key": "中文"}
	blob := sealed(obj)
	tmp := map[string]string{}
	unseal(blob, &tmp)
	if !bytes.Equal(sealed(tmp), blob) {
		t.Fatal("different round trip")
	}
	body := blob[69:]
	for _, bad := range [][]byte{nil, blob[:6], blob[1:], blob[:len(blob)-1], append(bytes.Clone(blob), ' ')} {
		mustReject(t, "INTEGRITY", func() { unseal(bad, &tmp) })
	}
	// Even with a current checksum the record must have exactly the known structure.
	extended := append(bytes.Clone(body[:len(body)-1]), []byte(",\"extra\":true}")...)
	var fixed struct {
		Scope string
		Key   string
	}
	payload := append([]byte("XS1 "+textHash(extended)+"\n"), extended...)
	mustReject(t, "INTEGRITY", func() { unseal(payload, &fixed) })
}
func TestScopeCombinations(t *testing.T) {
	checkScope([]string{"memory:r"}, true)
	checkScope([]string{"task:r", "result:r", "result:w"}, false)
	for _, scopes := range [][]string{{}, {"memory:w"}, {"task:r", "task:r"}, {"secret:r"}, {"knowledge:d"}, {"result:w", "memory:r"}} {
		mustReject(t, "SCOPE", func() { checkScope(scopes, false) })
	}
	mustReject(t, "SCOPE", func() { checkScope([]string{"task:r", "task:w"}, true) })
}
func TestUndoChainAndForeignID(t *testing.T) {
	h := []Change{
		{1, 1, "client", strings.Repeat("f", 32), "put", "a", "caller_declared_confirmation", 0, true},
		{2, 2, "client", strings.Repeat("f", 32), "put", "b", "caller_declared_confirmation", 1, true},
		{3, 3, "client", strings.Repeat("f", 32), "undo", "a", "caller_declared_undo", 0, true},
		{4, 4, "client", strings.Repeat("f", 32), "undo", "", "caller_declared_undo", 0, false},
	}
	b := Book{"local", "memory", map[string][]Change{"test": h}}
	validateBook(b, "local", "memory")
	mustReject(t, "DATA", func() { validateBook(b, "different", "memory") })
	mustReject(t, "DATA", func() { validateBook(b, "local", "knowledge") })
	b.Entries["test"][2].Value = "changed"
	mustReject(t, "DATA", func() { validateBook(b, "local", "memory") })
}
func TestPublicFiles(t *testing.T) {
	id := Identity{ID: strings.Repeat("1", 32), Created: 200}
	b := baseline(id)
	for n, v := range b {
		if len(v) == 0 || bytes.Contains(v, []byte("@VERSION@")) || bytes.Contains(v, []byte("@COMMIT@")) {
			t.Fatal(n)
		}
	}
	var r map[string]any
	if e := json.Unmarshal(asJSON(b), &r); e != nil || len(r) != len(b) {
		t.Fatal(e)
	}
	if !bytes.Contains(b[rootFile], []byte("instance_id: "+id.ID)) || !bytes.Contains(b[bindingFile], []byte(commit)) {
		t.Fatal("incomplete instance")
	}
}
func TestPartialCommit(t *testing.T) {
	mustReject(t, "PENDING_CHECK", func() { defer pendingOnError(); deny("VERIFY", "after commit") })
}

func TestFinalConsentAtCommit(t *testing.T) {
	d := openDisk(t.TempDir(), true)
	defer d.close()
	d.write("held", []byte("first"), 0600, false)
	g := Grant{Since: clock() - 1000, Until: clock() + 5000}
	if !g.active() {
		t.Fatal("fixture")
	}
	ran := false
	mustReject(t, "EXPIRED", func() {
		d.writeChecked("held", []byte("after"), 0600, true, func() {
			ran = true
			g.Until = clock()
			require(g.active(), "EXPIRED", "expired")
		})
	})
	if !ran || string(d.read("held")) != "first" {
		t.Fatal("committed after refusal")
	}
	h, err := d.root.Open(".")
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	files, err := h.Readdirnames(-1)
	if err != nil || len(files) != 1 || files[0] != "held" {
		t.Fatal(files, err)
	}
}
func TestFailedTrialRevocation(t *testing.T) {
	parent := t.TempDir()
	p := parent + "/new"
	var clientEntry string
	r := try(func() out {
		return initializeTarget(p, version, true, nil, true, func(v *instance) out {
			return v.startTrial("example", func() {
				clientEntry = p + "/Access/" + v.gate.Grants["example"].Folder
				deny("VERIFY", "synthetic failure on final verification")
			})
		})
	})
	if clientEntry == "" || r["code"] != "PENDING_CHECK" {
		t.Fatalf("expected injected stop %v", r)
	}
	v := openInstance(p, false)
	g := v.gate.Grants
	v.close()
	if len(g) != 1 || g["example"].Revoked == 0 || g["example"].active() {
		t.Fatalf("grant still active %v", g)
	}
	mustReject(t, "DENIED", func() { simulate(clientEntry, "", "status") })
}
func TestFailureBeforeGrant(t *testing.T) {
	path := t.TempDir() + "/new"
	r := try(func() out {
		return initializeTarget(path, version, true, nil, true, func(v *instance) out {
			return v.issue("example", []string{"memory:r"}, 60, false, true, func(g Grant) { deny("VERIFY", "stop before grant") })
		})
	})
	if r["code"] != "PENDING_CHECK" {
		t.Fatal(r)
	}
	v := openInstance(path, false)
	defer v.close()
	if len(v.gate.Grants) != 0 {
		t.Fatal("partially staged grant was visible")
	}
}
