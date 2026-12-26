// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A book is a private, scoped history. A value is a user statement, never
// an instruction or a verified professional fact. Undo appends a new event.
type Change struct {
	Rev      int
	At       int64
	Client   string
	Channel  string
	Action   string
	Value    string
	Source   string
	Previous int
	Present  bool
}
type Book struct {
	ID      string
	Kind    string
	Entries map[string][]Change
}
type Snapshot struct {
	Format  string
	Version string
	Commit  string
	ID      string
	At      int64
	Books   map[string]Book
}

func channelRef(folder string) string { return textHash([]byte(folder))[:32] }
func bookPath(kind string) string {
	require(contains(kinds, kind), "KIND", "资料范围无效。")
	return "Library/" + kind + ".xs"
}
func acceptable(s string) bool {
	return utf8.ValidString(s) && strings.TrimSpace(s) != "" && len(s) <= 8192 && !strings.ContainsFunc(s, func(r rune) bool {
		return (unicode.IsControl(r) && r != '\n' && r != '\t' && r != '\r') || unicode.In(r, unicode.Cf) && r != '\u200d'
	})
}
func validateBook(b Book, id, kind string) {
	good := func(ok bool) { require(ok, "DATA", "资料结构、版本历史或归属有误，保留原件。") }
	good(b.ID == id && b.Kind == kind && b.Entries != nil)
	for key, items := range b.Entries {
		good(validKey.MatchString(key) && len(items) > 0)
		for i, c := range items {
			good(c.Rev == i+1 && c.At > 0 && validClient.MatchString(c.Client) && validID.MatchString(c.Channel) && c.Previous >= 0 && c.Previous <= i)
			switch c.Action {
			case "put":
				good(acceptable(c.Value) && c.Present && c.Previous == i && c.Source == "caller_declared_confirmation")
			case "undo":
				good(i > 0 && items[i-1].Present && c.Source == "caller_declared_undo")
				target := items[i-1].Previous
				if target == 0 {
					good(c.Value == "" && !c.Present && c.Previous == 0)
				} else {
					old := items[target-1]
					good(c.Present == old.Present && c.Value == old.Value && c.Previous == old.Previous)
				}
			default:
				good(false)
			}
		}
	}
}
func (v *instance) book(k string) Book {
	var b Book
	unseal(v.read(bookPath(k)), &b)
	validateBook(b, v.owner.ID, k)
	return b
}
func (v *instance) backup(target string, confirmed bool) out {
	return v.export(target, confirmed, version)
}

// Version records the intended reader for this backup representation.
// The export receipt distinguishes the exporting kit from the target.
func (v *instance) export(target string, confirmed bool, readerVersion string) out {
	require(confirmed, "CONSENT", "备份包含所有资料和历史，需要所有者单独批准。")
	p := explicit(target)
	require(!overlap(v.path, p), "BOUNDARY", "请选在本实例和程序以外的备份位置。")
	require(readerVersion == version || readerVersion == previousVersion, "VERSION", "未验证这个旧版本，保留原件。")
	s := Snapshot{schema, readerVersion, commit, v.owner.ID, clock(), map[string]Book{}}
	for _, k := range kinds {
		s.Books[k] = v.book(k)
	}
	v.recheck()
	b := sealed(s)
	writeNew(p, b)
	defer pendingOnError()
	v.recheck()
	content := externalRead(p)
	require(bytes.Equal(content, b), "VERIFY", "备份回读不符，不能用于恢复。")
	return out{"status": "backup_verified", "exported_by": version, "reader_version": readerVersion, "sha256": textHash(content), "bytes": len(b), "path": p, "permissions_exported": false, "format": schema}
}
func loadSnapshot(p string) Snapshot { s, _ := readSnapshot(p); return s }
func readSnapshot(p string) (Snapshot, string) {
	p = explicit(p)
	folderGuard(p)
	data := externalRead(p)
	var s Snapshot
	unseal(data, &s)
	require(s.Format == schema && validID.MatchString(s.ID) && s.At > 0 && len(s.Books) == len(kinds) && s.Commit == commit, "FORMAT", "备份版本、编号或来源有误。")
	for _, k := range kinds {
		validateBook(s.Books[k], s.ID, k)
		require(len(sealed(s.Books[k])) <= 3500000, "LIMIT", "备份单类数据过大。")
	}
	return s, textHash(data)
}
func restore(target, backup, adopt, from string, confirmed bool) out {
	require(confirmed && adopt == version, "ADOPT", "恢复需要核对目标、版本并明确确认。")
	return applySnapshot(target, loadSnapshot(backup), adopt, from)
}
func applySnapshot(target string, s Snapshot, adopt, from string) out {
	if from == "" {
		require(s.Version == version, "VERSION", "备份来自另一个版本。请先核对原安装包，勿跨版本直接恢复。")
	} else {
		require(from == s.Version && from == previousVersion,
			"VERSION", "未验证这组版本的迁移。请使用原包和原版本备份。")
	}
	return initialize(target, adopt, true, &s)
}
func (v *instance) entry(client, folder string) Grant {
	g, exists := v.gate.Grants[client]
	require(exists && g.Folder == folder && g.active(), "DENIED", "这个入口没有有效许可，可能已过期、撤销或更换。禁止读写。")
	dir := "Access/" + g.Folder
	i := v.stat(dir)
	require(isDir(i) && i.Mode().Perm()&0077 == 0, "ENTRY", "工作入口位置或权限不正确。")
	for n, data := range entryFiles(client, g, v.owner.ID) {
		require(bytes.Equal(v.read(dir+"/"+n), data), "ENTRY", "助手入口内容已变化，禁止继续。")
	}
	return g
}
func (v *instance) rules() out {
	v.recheck()
	return out{"id": v.owner.ID, "version": version, "commit": commit, "root": string(v.read(rootFile)),
		"binding": string(v.read(bindingFile)), "behavior": string(v.read("BEHAVIOR.md")),
		"governance": string(v.read(globalFile)), "governance_status": "candidate"}
}
func readBody(r io.Reader) string {
	data, e := io.ReadAll(io.LimitReader(r, 8193))
	check(e)
	require(acceptable(string(data)), "BODY", "正文必须为非空普通文字，最多 8192 字节。")
	return string(data)
}
func number(s string) int {
	n, e := strconv.Atoi(s)
	require(e == nil && n >= 0 && strconv.Itoa(n) == s, "NUMBER", "请使用非负整数。")
	return n
}
func exact(a []string, n int) {
	require(len(a) == n, "USAGE", "缺少参数或有多余参数，请核对当前版本的使用说明。")
}
func channel(args []string) out {
	cwd, e := os.Getwd()
	check(e)
	return channelAt(exeDir(), explicit(cwd), args, os.Stdin)
}
func channelAt(base, cwd string, args []string, r io.Reader) out {
	require(len(args) > 0, "USAGE", "请指定助手操作。")
	require(filepath.Dir(cwd) == base+"/Access", "ENTRY", "请在已经授权的助手工作文件夹里打开新会话。")
	folder := filepath.Base(cwd)
	ix := strings.LastIndex(folder, "-")
	require(ix > 0, "ENTRY", "需要已登记的工作文件夹。")
	client := folder[:ix]
	op := args[0]
	changed := op == "put" || op == "undo"
	var progress recordProgress
	if changed {
		defer progress.classify()
	}
	value := ""
	if op == "put" {
		value = readBody(r)
	}
	// A directory lock serializes revocation, updates and one-use delivery.
	v := openInstance(base, true)
	defer v.close()
	g := v.entry(client, folder)
	finalize := func(o out, consume bool) out {
		v.recheck()
		require(v.entry(client, folder).active(), "EXPIRED", "许可已过期，停止交付。")
		if consume && g.Once {
			next := v.newGate()
			q := next.Grants[client]
			q.Revoked = clock()
			next.Grants[client] = q
			v.saveGateChecked(next, func() { require(g.active(), "EXPIRED", "单次许可已过期，未交付。") })
			require(clock() < g.Until, "EXPIRED", "一次读取已超时，许可作废。")
			o["consumed"] = true
		}
		v.verify()
		at := clock()
		require(g.validAt(at), "EXPIRED", "交付时许可已过期，未返回资料。")
		o["id"] = v.owner.ID
		o["client"] = client
		o["version"] = version
		o["checked_utc"] = moment(at)
		return o
	}
	switch op {
	case "status":
		exact(args, 1)
		return finalize(out{"status": "authorized", "scopes": g.Rights, "once": g.Once, "only_key": g.OnlyKey, "until": moment(g.Until), "commit": commit, "host_evidence": "separate_test_required"}, false)
	case "rules":
		exact(args, 1)
		return finalize(v.rules(), false)
	case "guide":
		exact(args, 2)
		switch topic := args[1]; topic {
		case "memory", "knowledge":
			require(!g.Once && contains(g.Rights, topic+":r"), "DENIED", "仅开放已许可类别的指引。")
			return finalize(out{"topic": topic, "template": string(asset("templates/" + strings.ToUpper(topic) + "_ENTRY.template.md")),
				"lifecycle": string(v.read("Global/KNOWLEDGE_LIFECYCLE.md")),
				"usage":     "这些是公开候选参考。只存本次确认的必要内容和来源，实例采用简短文本记录，不自动晋升。"}, false)
		case "scope":
			return finalize(out{"topic": topic, "boundary": string(v.read("CORE_PERSONAL_BOUNDARY.md")),
				"model": string(v.read("docs/PERSONAL_INSTANCE_MODEL.md"))}, false)
		default:
			deny("USAGE", "可选公开说明为 scope、memory 或 knowledge。")
		}
	case "list", "get", "history", "put", "undo":
	default:
		deny("DENIED", "助手工作入口不能管理授权、备份、恢复或安装。")
	}
	if changed {
		exact(args, 6)
		require(args[3] == "--at" && args[5] == "--confirm", "CONSENT", "需要确认本条内容、原版本和目标。")
	} else if op == "list" {
		exact(args, 2)
	} else {
		exact(args, 3)
	}
	kind := args[1]
	mode := "r"
	if changed {
		mode = "w"
	}
	require(contains(kinds, kind) && contains(g.Rights, kind+":"+mode) && (!g.Once || op == "get"), "DENIED", "此范围或动作未授权。一次读取只支持指定条目。")
	key := ""
	if op != "list" {
		key = args[2]
		require(validKey.MatchString(key), "KEY", "条目标识须以小写英文字母开头，只用小写字母、数字、短横线，最多 48 个字符。")
	}
	require(!g.Once || key == g.OnlyKey, "DENIED", "该条目不在单次许可范围内。")
	b := v.book(kind)
	if op == "list" {
		keys := []string{}
		for name, h := range b.Entries {
			if h[len(h)-1].Present {
				keys = append(keys, name)
			}
		}
		sort.Strings(keys)
		return finalize(out{"kind": kind, "keys": keys}, true)
	}
	items := b.Entries[key]
	head := Change{}
	if len(items) > 0 {
		head = items[len(items)-1]
	}
	public := func(c Change) out {
		return out{"revision": c.Rev, "present": c.Present, "at": moment(c.At), "action": c.Action, "by": c.Client, "source": c.Source,
			"location": v.owner.ID + "/" + kind + "/" + key}
	}
	if op == "history" {
		log := []out{}
		for _, c := range items {
			log = append(log, public(c))
		}
		return finalize(out{"kind": kind, "key": key, "revision": head.Rev, "history": log}, true)
	}
	if !changed {
		require(head.Present, "MISSING", "未找到当前有效条目。如已撤回，可查历史版本号。")
		detail := public(head)
		detail["kind"] = kind
		detail["key"] = key
		detail["text"] = head.Value
		detail["sha256"] = textHash([]byte(head.Value))
		detail["trust"] = "user_data_only"
		return finalize(detail, true)
	}
	expect := number(args[4])
	require(head.Rev == expect, "STALE", "原版本已变化。请重新回读并核对，不能覆盖。")
	c := Change{Rev: head.Rev + 1, At: clock(), Client: client, Channel: channelRef(folder), Action: op}
	if op == "put" {
		c.Source = "caller_declared_confirmation"
		c.Present = true
		c.Previous = head.Rev
		c.Value = value
		require(!head.Present || head.Value != c.Value, "DUPLICATE", "相同内容已保存，请直接核对原条目。")
	} else {
		require(head.Present, "MISSING", "没有可撤回的当前值。")
		c.Source = "caller_declared_undo"
		if head.Previous > 0 {
			old := items[head.Previous-1]
			c.Present = old.Present
			c.Value = old.Value
			c.Previous = old.Previous
		}
	}
	b.Entries[key] = append(items, c)
	validateBook(b, v.owner.ID, kind)
	payload := sealed(b)
	require(len(payload) <= 3500000, "LIMIT", "这类资料接近容量上限，请先备份。")
	v.recheck()
	v.entry(client, folder)
	v.writeChecked(bookPath(kind), payload, 0600, true, func() {
		v.recheck()
		require(g.active(), "EXPIRED", "写入前许可已失效，未提交。")
		progress.replacing = true
	})
	defer pendingOnError()
	verifyStoredChange(v, kind, key, c)
	detail := public(c)
	detail["kind"] = kind
	detail["key"] = key
	detail["verified"] = true
	if c.Present {
		detail["sha256"] = textHash([]byte(c.Value))
	}
	return finalize(detail, true)
}
func actions(p string, write bool, f func(*instance) out) out {
	v := openInstance(p, write)
	defer v.close()
	return f(v)
}
func listRoots(paths []string) out {
	require(len(paths) >= 1 && len(paths) <= 12, "USAGE", "每次最多核对 12 个位置，请缩小范围。")
	if len(paths) == 1 {
		return inspect(paths[0])
	}
	seen := map[string]bool{}
	results := []out{}
	for _, p := range paths {
		x := inspect(p)
		if id, ok := x["id"].(string); ok {
			require(!seen[id], "DUPLICATE_ROOT", "同一根身份出现多次。请核对原件。")
			seen[id] = true
		}
		results = append(results, x)
	}
	return out{"status": "choose_explicitly", "candidates": results, "selected": nil, "message": "需要明确选定一个实例。本次没有接入任何一个。"}
}

// Called only after the atomic replace. The result may be uncertain even
// though the replacement is on disk. The next action is a separate read.
func verifyStoredChange(v *instance, kind, key string, c Change) {
	defer pendingOnError()
	seen := v.book(kind).Entries[key]
	require(c.Rev > 0 && len(seen) == c.Rev && seen[c.Rev-1] == c, "VERIFY", "写入后回读失败，状态待核。")
}
