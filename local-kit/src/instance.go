// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

//go:embed assets
var assets embed.FS

// The kit release, embedded material and storage format have separate versions.
const version = "1.0.0"
const previousVersion = "1.0.0-rc.2"
const releaseStage = "stable"

const commit = "7ca77df519f8a8ec4385f447083868e3e650aa54"
const tree = "48cb87e7d71bce47aa4b00ecceb907f836b6cc0f"
const rootFile = "XINGSHU_ROOT.md"
const gateFile = "Private/Access.xs"
const bindingFile = "CORE_BINDING.md"
const globalFile = "Global/00_GLOBAL_GOVERNANCE.md"
const schema = "xs-local-1.0rc1"
const entryShell = "#!/bin/sh\nset -eu\nPATH=/usr/bin:/bin\nunset CDPATH\nexport PATH\ncd -P \"$(dirname \"$0\")\"\nexec \"$(cd -P ../.. && pwd -P)/xs\" channel \"$@\"\n"

var kinds = []string{"memory", "knowledge", "task", "result"}
var validID = regexp.MustCompile("^[a-f0-9]{32}$")
var validKey = regexp.MustCompile("^[a-z][a-z0-9-]{0,47}$")
var validClient = regexp.MustCompile("^[a-z][a-z0-9-]{0,23}$")

func asset(name string) []byte { b, e := assets.ReadFile("assets/" + name); check(e); return b }
func bind(s string) string {
	return strings.NewReplacer("@VERSION@", version, "@COMMIT@", commit, "@TREE@", tree, "@REVIEW@", reminder).Replace(s)
}
func clock() int64           { return time.Now().UTC().UnixMilli() }
func moment(ms int64) string { return time.UnixMilli(ms).UTC().Format(time.RFC3339Nano) }
func contains(a []string, v string) bool {
	for _, s := range a {
		if s == v {
			return true
		}
	}
	return false
}

type Identity struct {
	Schema       string
	ID           string
	Version      string
	PublicCommit string
	Location     string
	Created      int64
	RestoredFrom string
	Executable   string
}
type Grant struct {
	Folder       string
	OnlyKey      string
	Rights       []string
	Since, Until int64
	Once         bool
	Revoked      int64
}
type Gate struct {
	ID     string
	Serial int
	Grants map[string]Grant
}
type instance struct {
	*disk
	owner Identity
	gate  Gate
}

func baseline(id Identity) map[string][]byte {
	marker := strings.Replace(string(asset("templates/XINGSHU_ROOT.template.md")), "core_adoption_state: not_configured", "core_adoption_state: pinned_candidate\ninstance_id: "+id.ID+"\nkit_version: "+version, 1)
	marker = strings.Replace(marker, "status: candidate", "status: local_instance", 1)
	marker = strings.Split(marker, "# XINGSHU Personal Instance Root")[0] +
		"# 星枢 · 私人本地实例\n\n本机所有者已为本目录选择固定版本。每个助手独立授权。标识不授予数据访问权。\n公共治理保持候选。接入前先核对同级 AGENTS.md 和 CORE_BINDING.md。\n"
	agents := strings.Replace(string(asset("templates/AGENTS.template.md")), "type: agent-entry-template", "type: agent-entry", 1)
	agents = strings.Replace(agents, "# AI Agent Entry Template（AI 代理接入模板）", bind(string(asset("ROOT_GUIDE.md")))+"\n\n# 通用接入模板原文与约束", 1)
	b := bind("# 本机采用记录\n\n- 本地工具版本 @VERSION@\n- 内置公共材料基线 @COMMIT@\n- 公共材料源码树 @TREE@\n" +
		"- 采用时间 " + moment(id.Created) + "\n- 实例 " + id.ID + "\n- 选择依据 调用方已声明获得本机所有者确认，需另核实际批准\n" +
		"- 范围 本机按需的工作入口、通用模板、规则和私人覆盖层。公共治理 v0.1 仍为 candidate。无联网或后台服务。\n" +
		"- 约束 检查包外位置、物理目录、身份和固定文件。目录建立不自动授予任何助手权限。客户端身份和实际能力需要另验。\n" +
		"- 撤回 停用旧入口，单独保留原件和备份。升级只向新目录显式恢复。\n")
	if id.RestoredFrom != "" {
		b += "- 另行恢复自 " + id.RestoredFrom + "，旧授权不继承。\n"
	}
	return map[string][]byte{rootFile: []byte(marker), "AGENTS.md": []byte(agents), bindingFile: []byte(b),
		"BEHAVIOR.md": []byte(bind(string(asset("BEHAVIOR.md")))), globalFile: asset(globalFile),
		"Global/KNOWLEDGE_LIFECYCLE.md":   asset("Global/KNOWLEDGE_LIFECYCLE.md"),
		"CORE_PERSONAL_BOUNDARY.md":       asset("CORE_PERSONAL_BOUNDARY.md"),
		"docs/PERSONAL_INSTANCE_MODEL.md": asset("docs/PERSONAL_INSTANCE_MODEL.md")}
}
func kitTag() []byte { return []byte("XINGSHU Local Kit " + version + "\n" + commit + "\n") }
func checkKit() {
	dir := exeDir()
	require(exists(dir+"/.xs-kit"), "KIT_ONLY", "此操作只在原安装包开放。请返回原包管理，助手工作入口不能办理。")
	d := openDisk(dir, false)
	defer d.close()
	require(bytes.Equal(d.read(".xs-kit"), kitTag()) && bytes.Equal(d.read("AGENTS.md"), []byte(bind(string(asset("START.md"))))), "KIT_MISMATCH", "入口与固定版本不匹配。请重新取得经核验的完整原包。")
	require(!d.has(rootFile) && !d.has("Private"), "BOUNDARY", "程序目录与私人目录混用，已停止。")
	d.verify()
}
func checkScope(rights []string, once bool) {
	require(len(rights) > 0 && len(rights) <= 8, "SCOPE", "请选择具体资料和读写范围。")
	seen := map[string]bool{}
	for _, s := range rights {
		k, m, ok := strings.Cut(s, ":")
		require(ok && contains(kinds, k) && (m == "r" || m == "w") && !seen[s], "SCOPE", "权限不合法或重复，未更改原授权。")
		if m == "w" {
			require(contains(rights, k+":r") && !once, "SCOPE", "写入必须同时允许同类回读。一次许可只支持读取。")
		}
		seen[s] = true
	}
}
func (g Grant) validAt(t int64) bool { return g.Revoked == 0 && t >= g.Since && t < g.Until }
func (g Grant) active() bool         { return g.validAt(clock()) }
func (v *instance) loadGate() Gate {
	var g Gate
	unseal(v.read(gateFile), &g)
	require(g.ID == v.owner.ID && g.Serial >= 0 && g.Grants != nil, "GATE", "授权记录不匹配，停止访问。")
	for client, p := range g.Grants {
		require(validClient.MatchString(client) && strings.HasPrefix(p.Folder, client+"-") && validID.MatchString(strings.TrimPrefix(p.Folder, client+"-")) && p.Since > 0 && p.Until > p.Since && p.Until-p.Since <= 86400000 && p.Revoked >= 0, "GATE", "授权结构不符合规定，停止访问。")
		checkScope(p.Rights, p.Once)
		require((p.Once && len(p.Rights) == 1 && validKey.MatchString(p.OnlyKey)) || (!p.Once && p.OnlyKey == ""), "SCOPE", "许可条目不匹配。")
	}
	return g
}
func (v *instance) recheck() {
	v.verify()
	require(bytes.Equal(v.read("Private/Identity.xs"), sealed(v.owner)) && v.owner.Location == v.binding(), "WRONG_ROOT", "存储、路径或身份已变化。")
	for name, b := range baseline(v.owner) {
		require(bytes.Equal(v.read(name), b), "BASELINE", "入口、根标识或规则与已采用版本不符。停止接入并保留原件。")
	}
	require(bytes.Equal(v.read(gateFile), sealed(v.gate)), "AUTH_CHANGED", "访问许可已变化，需重新检查。")
	for _, q := range []string{"Access", "Private", "Library", "Global", "docs"} {
		i := v.stat(q)
		require(isDir(i) && i.Mode().Perm()&0077 == 0, "LINK", "实例子目录不安全，请核对所有者和权限。")
	}
	v.verify()
}
func (v *instance) saveGate(g Gate) { v.saveGateChecked(g, nil) }
func (v *instance) saveGateChecked(g Gate, last func()) {
	v.recheck()
	g.Serial++
	v.writeChecked(gateFile, sealed(g), 0600, true, func() {
		v.recheck()
		if last != nil {
			last()
		}
	})
	defer pendingOnError()
	v.gate = v.loadGate()
	require(bytes.Equal(asJSON(g), asJSON(v.gate)), "GATE", "未能核实最新授权，已停止。")
	v.recheck()
}
func (v *instance) newGate() Gate { var g Gate; unseal(sealed(v.gate), &g); return g }
func runningHash() string {
	b, e := os.ReadFile(exePath())
	check(e)
	return textHash(b)
}
func openInstance(path string, write bool) *instance {
	p := explicit(path)
	d := openDisk(p, write)
	ok := false
	defer func() {
		if !ok {
			d.close()
		}
	}()
	d.private = true
	d.verify()
	require(d.has(rootFile), "NO_ROOT", "未找到根标识，保留现状。请选实例本身。")
	require(d.has("Private") && isDir(d.stat("Private")) && d.has("Private/Identity.xs"), "LEGACY", "识别到其他版本或不完整的实例。只保留和核对，请用原入口接续，不能在这里新建。")
	require(d.identity.Mode().Perm()&0077 == 0, "MODE", "私人目录对其他用户开放。请所有者核对权限后再试。")
	v := &instance{disk: d}
	unseal(d.read("Private/Identity.xs"), &v.owner)
	i := v.owner
	require(i.Schema == schema && i.PublicCommit == commit && i.Version == version, "VERSION", "已绑定另一版本，请使用原包。不能原地升级。")
	require(validID.MatchString(i.ID) && i.Created > 0 && i.Location == d.binding() && (i.RestoredFrom == "" || validID.MatchString(i.RestoredFrom)), "WRONG_ROOT", "根位置或身份不符。请连接原存储，不能沿用复制件。")
	require(i.Executable == textHash(d.read("xs")) && i.Executable == runningHash(), "PROGRAM", "私人入口程序与创建时不一致，已停止。")
	v.gate = v.loadGate()
	v.recheck()
	ok = true
	return v
}
func (v *instance) status() out {
	v.recheck()
	at := clock()
	grants := out{}
	for client, g := range v.gate.Grants {
		state := "expired"
		if g.Revoked != 0 {
			state = "revoked"
		} else if g.validAt(at) {
			state = "authorized"
		}
		grants[client] = out{"state": state, "scopes": g.Rights, "until": moment(g.Until), "once": g.Once, "only_key": g.OnlyKey}
	}
	return out{"status": "local_instance", "stage": releaseStage, "path": v.path, "version": version, "commit": commit, "id": v.owner.ID, "permissions": grants,
		"governance": "candidate", "host_evidence": "separate_test_required", "checked_utc": moment(at)}
}
func inspect(p string) out {
	p = explicit(p)
	noAlias(filepath.Dir(p))
	if exists(p) {
		noAlias(p)
		if exists(p + "/" + rootFile) {
			v := openInstance(p, false)
			defer v.close()
			return v.status()
		}
		require(directoryEmpty(p), "NOT_EMPTY", "这个文件夹内有其他资料或旧入口。请保留并另选一个空目录。")
	}
	folderGuard(p)
	checkDestination(p)
	return out{"status": "not_initialized", "path": p, "version": version, "commit": commit, "permissions": out{}, "message": "仅核对位置。请确认是首次新建，或另选已有实例。"}
}
func initialize(path, adopt string, confirmed bool, backup *Snapshot) out {
	return initializeTarget(path, adopt, confirmed, backup, backup != nil, nil)
}
func initializeTarget(path, adopt string, confirmed bool, backup *Snapshot, fresh bool, finish func(*instance) out) out {
	require(confirmed && adopt == version, "ADOPT", "尚未明确确认此版本和目录，未创建。")
	p := explicit(path)
	if fresh {
		require(!exists(p), "EXISTS", "只接受全新目标，不接管已有目录。")
	}
	original, e := os.Lstat(p)
	newDirectory := os.IsNotExist(e)
	if !newDirectory {
		check(e)
	}
	state := inspect(p)
	if state["status"] == "local_instance" {
		require(!fresh, "EXISTS", "目标已存在。")
		state["reused"] = true
		return state
	}
	folderGuard(p)
	exe := externalRead(exePath())
	if fresh || newDirectory {
		check(os.Mkdir(p, 0700))
		original, e = os.Lstat(p)
		check(e)
	}
	d := openDisk(p, true)
	defer d.close()
	d.private = true
	d.verify()
	require(os.SameFile(original, d.identity), "CHANGED", "所选空目录已变化，停止初始化。")
	require(directoryEmpty(p), "NOT_EMPTY", "发现已有文件，未覆盖。")
	check(d.handle.Chmod(0700))
	d.verify()
	id := Identity{Schema: schema, ID: randomID(), Version: version, PublicCommit: commit, Location: d.binding(), Created: clock(), Executable: textHash(exe)}
	if backup != nil {
		id.RestoredFrom = backup.ID
	}
	for _, q := range []string{"Global", "docs", "Access", "Private", "Library"} {
		d.mkdir(q)
	}
	for name, b := range baseline(id) {
		if name != rootFile {
			d.write(name, b, 0600, false)
		}
	}
	d.write("xs", exe, 0700, false)
	d.write("Private/Identity.xs", sealed(id), 0600, false)
	d.write(gateFile, sealed(Gate{ID: id.ID, Grants: map[string]Grant{}}), 0600, false)
	for _, k := range kinds {
		s := Book{ID: id.ID, Kind: k, Entries: map[string][]Change{}}
		if backup != nil {
			s.Entries = backup.Books[k].Entries
		}
		d.write(bookPath(k), sealed(s), 0600, false)
	}
	// Hold the same exclusive lock from creation through final verification.
	v := &instance{disk: d, owner: id}
	v.gate = v.loadGate()
	require(len(v.gate.Grants) == 0 && v.gate.Serial == 0 && bytes.Equal(d.read("Private/Identity.xs"), sealed(id)) && textHash(d.read("xs")) == id.Executable, "VERIFY", "新实例核对未通过。")
	for _, k := range kinds {
		b := v.book(k)
		if backup != nil {
			require(bytes.Equal(asJSON(b.Entries), asJSON(backup.Books[k].Entries)), "VERIFY", "恢复内容回读不符。")
		}
	}
	for name, b := range baseline(id) {
		if name != rootFile {
			require(bytes.Equal(d.read(name), b), "VERIFY", "入口回读未通过。")
		}
	}
	// The root marker is the last commit, after data and permission readback.
	d.write(rootFile, baseline(id)[rootFile], 0600, false)
	defer pendingOnError()
	s := v.status()
	s["reused"] = false
	if backup != nil {
		s["restored_from"] = backup.ID
	}
	if finish != nil {
		return finish(v)
	}
	return s
}
func entryFiles(alias string, g Grant, id string) map[string][]byte {
	guide := strings.NewReplacer("@ALIAS@", alias, "@ID@", id).Replace(bind(string(asset("CHANNEL.md"))))
	return map[string][]byte{
		"xs": []byte(entryShell), "AGENTS.md": []byte(guide),
		"ACCESS.md": []byte(fmt.Sprintf("# 星枢 · 助手工作入口\n\n实例 %s\n\n助手代号 %s\n\n到期时间 %s\n\n每次先运行 ./xs status 核对实时许可。请勿根据这个文件推定授权。\n", id, alias, moment(g.Until)))}
}
func (v *instance) grant(client string, rights []string, seconds int, once, confirmed bool, keys ...string) out {
	return v.issue(client, rights, seconds, once, confirmed, nil, keys...)
}
func (v *instance) issue(client string, rights []string, seconds int, once, confirmed bool, prepare func(Grant), keys ...string) out {
	require(confirmed, "CONSENT", "未收到所有者明确批准，原授权不变。")
	require(validClient.MatchString(client) && seconds >= 1 && seconds <= 86400, "REQUEST", "助手代号或有效期无效，有效期须在 1 秒到 24 小时之间。")
	checkScope(rights, once)
	onlyKey := ""
	if once {
		require(len(rights) == 1 && len(keys) == 1 && validKey.MatchString(keys[0]), "SCOPE", "单次许可需明确一个类别和一个条目标识。")
		onlyKey = keys[0]
	}
	sort.Strings(rights)
	now := clock()
	g := Grant{OnlyKey: onlyKey, Folder: client + "-" + randomID(), Since: now, Until: now + int64(seconds)*1000, Rights: rights, Once: once}
	v.recheck()
	dir := "Access/" + g.Folder
	v.mkdir(dir)
	for k, b := range entryFiles(client, g, v.owner.ID) {
		mode := os.FileMode(0600)
		if k == "xs" {
			mode = 0700
		}
		v.write(dir+"/"+k, b, mode, false)
	}
	if prepare != nil {
		prepare(g)
	}
	next := v.newGate()
	next.Grants[client] = g
	v.saveGateChecked(next, func() { require(g.active(), "EXPIRED", "创建入口时已超时，没有启用新许可。") })
	defer pendingOnError()
	require(g.active(), "EXPIRED", "本次授权已过期，请重新确认时间。")
	return out{"status": "authorized", "client": client, "scopes": rights, "once": once, "only_key": onlyKey, "until": moment(g.Until), "entry": filepath.Join(v.path, dir), "id": v.owner.ID, "host_evidence": "separate_test_required"}
}
func (v *instance) revoke(client string) out {
	next := v.newGate()
	g, ok := next.Grants[client]
	require(ok, "UNKNOWN", "没有这个助手的授权。")
	if g.Revoked == 0 {
		g.Revoked = clock()
		next.Grants[client] = g
		v.saveGate(next)
	}
	defer pendingOnError()
	require(!v.loadGate().Grants[client].active(), "GATE", "未能确认撤销。")
	return out{"client": client, "status": "revoked", "id": v.owner.ID, "message": "星枢旧入口已关闭。请另行解除客户端的文件夹和系统访问权。"}
}
