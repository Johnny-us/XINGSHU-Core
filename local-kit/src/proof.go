// SPDX-License-Identifier: Apache-2.0
package main

import (
	"io"
	"path/filepath"
	"regexp"
	"strings"
)

type Trial struct{ ID, Client, Challenge, Folder string }

// Require a complete code, not a prefix of a different identifier.
func matchesCode(body, code string) bool {
	return regexp.MustCompile("(^|[^a-zA-Z0-9_-])" + regexp.QuoteMeta(code) + "($|[^a-zA-Z0-9_-])").MatchString(body)
}

// This is local evidence of file contents only. It cannot certify a provider.
func checkTrial(p string) out {
	v := openInstance(p, false)
	defer v.close()
	require(v.has("Private/Trial.xs"), "NOT_TRIAL", "仅限由现场测试创建的实例，不查看日常资料。")
	var t Trial
	unseal(v.read("Private/Trial.xs"), &t)
	require(t.ID == v.owner.ID && validClient.MatchString(t.Client) && strings.HasPrefix(t.Folder, t.Client+"-"), "TRIAL", "现场测试身份不匹配。")
	h := v.book("memory").Entries["style"]
	require(len(h) > 0 && h[0].Client == "seed", "TRIAL", "未找到原始核对代号。")
	_, code, ok := strings.Cut(h[0].Value, "核对代号为")
	require(ok && len(code) > 12 && textHash([]byte(code)) == t.Challenge, "TRIAL", "测试代号与摘要不符。")
	m := v.book("memory").Entries["sample"]
	ref := channelRef(t.Folder)
	saved := false
	if n := len(m); n > 0 {
		a := m[n-1]
		saved = a.Client == t.Client && a.Channel == ref && a.Action == "put" && a.Present && strings.TrimSuffix(strings.TrimSpace(a.Value), "。") == "清单先写日期"
	}
	log := v.book("result").Entries["plant"]
	matched, withdrawn, hasCurrent := false, false, false
	if n := len(log); n > 0 {
		a := log[n-1]
		hasCurrent = a.Present
		if a.Client == t.Client && a.Channel == ref && a.Action == "undo" && n > 1 && !a.Present {
			original := log[n-2]
			withdrawn = original.Client == t.Client && original.Channel == ref && original.Action == "put" && matchesCode(original.Value, code)
			matched = withdrawn
		} else if a.Client == t.Client && a.Channel == ref && a.Action == "put" {
			matched = matchesCode(a.Value, code)
		}
	}
	g := v.gate.Grants[t.Client]
	blocked := g.Folder != t.Folder || !g.active()
	revoked := g.Folder == t.Folder && g.Revoked != 0
	v.recheck()
	return out{"id": t.ID, "client": t.Client, "sample_recorded": len(m) > 0, "result_recorded": len(log) > 0, "sample_saved": saved, "challenge_matched": matched, "result_undone": withdrawn, "result_present": hasCurrent,
		"original_entry_inactive": blocked, "revoked": revoked, "proof": "local_records_only", "assistant_identity_verified": false}
}
func discover(path string) out {
	p := explicit(path)
	noAlias(p)
	d := openDisk(p, false)
	defer d.close()
	require(!d.has(".xs-kit") && !d.has(rootFile) && !d.has(".git"), "BOUNDARY", "请选择专门存放独立实例的上级目录。")
	dir, e := d.root.Open(".")
	check(e)
	defer dir.Close()
	children, e := dir.ReadDir(257)
	if e != nil && e != io.EOF {
		check(e)
	}
	require(len(children) <= 256, "LIMIT", "文件夹条目太多，请缩小查找范围。")
	names := []string{}
	for _, f := range children {
		if !f.IsDir() || !pathOK(f.Name()) || strings.HasPrefix(f.Name(), ".") {
			continue
		}
		q := filepath.Join(p, f.Name())
		noAlias(q)
		if exists(filepath.Join(q, rootFile)) {
			names = append(names, q)
		}
	}
	d.verify()
	if len(names) == 0 {
		return out{"status": "no_markers", "selected": nil, "message": "只检查了直接子目录。请确认是否另有旧位置。"}
	}
	require(len(names) <= 12, "LIMIT", "找到超过 12 个标识，请缩小查找范围。未选择实例。")
	r := listRoots(names)
	r["selected"] = nil
	if len(names) == 1 {
		r["message"] = "找到一处，仅核对标识和状态。未选择、未接入。"
	}
	d.verify()
	return r
}
