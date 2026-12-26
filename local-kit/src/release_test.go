// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseAndEntryText(t *testing.T) {
	r := execute([]string{"version"})
	if r["stage"] != "stable" || r["version"] != "1.0.0" || r["source_tag"] != "v1.0.0" || r["public_baseline"] != commit {
		t.Fatal(r)
	}
	for _, word := range []string{"可见且获准", "按含义查重", "唯一正本", "另行读取", "另起一行", "唯一位置", "未实施", "已提交待核", "严格格式", "无变化说明依据"} {
		if !strings.Contains(reminder, word) {
			t.Fatal(word)
		}
	}
	for _, n := range []string{"START.md", "ROOT_GUIDE.md", "BEHAVIOR.md", "CHANNEL.md"} {
		page := bind(string(asset(n)))
		if strings.Count(page, reminder) != 1 || strings.Contains(page, "@REVIEW@") {
			t.Fatal(n)
		}
	}
	for _, op := range []string{"inspect", "discover", "init", "status", "rules", "entry", "channel"} {
		got := execute([]string{op, "invalid", "bad", "args", "bad", "bad"})
		if got["ok"] != false || got["review_prompt"] != reminder || got["code"] == nil {
			t.Fatal(op)
		}
	}
}

func TestRealRecordReadbackAndRecovery(t *testing.T) {
	root := filepath.Join(t.TempDir(), "example")
	created := initialize(root, version, true, nil)
	entry := actions(root, true, func(v *instance) out {
		return v.grant("example", []string{"memory:r", "memory:w"}, 60, false, true)
	})["entry"].(string)
	written := simulate(entry, "按主题整理", "put", "memory", "style", "--at", "0", "--confirm")
	written["ok"] = true
	recordReceipt([]string{"channel", "put"}, written)
	if written["write_state"] != "committed" || written["verification_scope"] != "internal_readback" {
		t.Fatal(written)
	}
	v := openInstance(root, true)
	defer v.close()
	c := v.book("memory").Entries["style"][0]
	verifyStoredChange(v, "memory", "style", c)
	// Verification encounters a different revision or a temporarily
	// unavailable original. Neither condition may cause another write.
	testPending := func(want Change) {
		t.Helper()
		got := try(func() out { verifyStoredChange(v, "memory", "style", want); return out{} })
		recordReceipt([]string{"channel", "put"}, got)
		if got["code"] != "PENDING_CHECK" || got["write_state"] != "committed_pending_check" || got["text"] != nil {
			t.Fatal(got)
		}
	}
	wrong := c
	wrong.Rev++
	testPending(wrong)
	wrong = c
	wrong.Value = "另一个值"
	testPending(wrong)
	book := filepath.Join(root, bookPath("memory"))
	if err := os.Rename(book, book+".held"); err != nil {
		t.Fatal(err)
	}
	testPending(c)
	if err := os.Rename(book+".held", book); err != nil {
		t.Fatal(err)
	}
	verifyStoredChange(v, "memory", "style", c)
	if c.Value != "按主题整理" || c.Rev != 1 || written["location"] != created["id"].(string)+"/memory/style" {
		t.Fatal("unexpected record")
	}
}
func TestUnconfirmedWriteResponse(t *testing.T) {
	for code, want := range map[string]string{"PERMISSION": "not_submitted", "DENIED": "not_submitted", "STALE": "not_submitted", "IO": "unknown", "STOP": "unknown", "PENDING_CHECK": "committed_pending_check"} {
		r := out{"ok": false, "code": code}
		recordReceipt([]string{"channel", "undo"}, r)
		if r["write_state"] != want || r["code"] != code || r["ok"] != false {
			t.Fatal(r)
		}
	}
	r := out{"ok": false, "code": "PENDING_CHECK"}
	recordReceipt([]string{"channel", "get"}, r)
	if r["write_state"] != nil {
		t.Fatal("read classified as a record change")
	}
}
func TestBoundariesAndExactCode(t *testing.T) {
	g := Grant{Since: 2, Until: 9}
	if g.validAt(1) || !g.validAt(2) || !g.validAt(8) || g.validAt(9) {
		t.Fatal("grant boundary")
	}
	code := "风铃-123456789abc"
	if !matchesCode("代号 "+code+"。", code) || matchesCode(code+"0", code) || matchesCode("X"+code, code) {
		t.Fatal("code boundary")
	}
	id := Identity{ID: strings.Repeat("c", 32), Created: 42}
	files := baseline(id)
	if !bytes.Contains(files[rootFile], []byte("status: local_instance")) || !bytes.Contains(files["AGENTS.md"], []byte(reminder)) || !bytes.Contains(files["BEHAVIOR.md"], []byte(reminder)) || !bytes.Contains(files[globalFile], []byte("status: candidate")) {
		t.Fatal("unexpected generated markers")
	}
}

func TestCommitStageAndCleanup(t *testing.T) {
	// Reject an I/O failure just before the replacement, after staging.
	d := openDisk(t.TempDir(), true)
	defer d.close()
	d.write("original", []byte("kept"), 0600, false)
	attempt := func(replacing bool) out {
		progress := recordProgress{}
		r := try(func() out {
			defer progress.classify()
			d.writeChecked("original", []byte("new"), 0600, true, func() {
				progress.replacing = replacing
				deny("IO", "simulated failure")
			})
			return out{}
		})
		recordReceipt([]string{"channel", "put"}, r)
		return r
	}
	early := attempt(false)
	if early["code"] != "PRE_COMMIT_IO" || early["write_state"] != "not_submitted" {
		t.Fatal(early)
	}
	uncertain := attempt(true)
	if uncertain["code"] != "IO" || uncertain["write_state"] != "unknown" {
		t.Fatal(uncertain)
	}
	if string(d.read("original")) != "kept" {
		t.Fatal("changed during staging")
	}
	dir, err := d.root.Open(".")
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	files, err := dir.Readdirnames(-1)
	if err != nil || len(files) != 1 || files[0] != "original" {
		t.Fatal(files, err)
	}
}
