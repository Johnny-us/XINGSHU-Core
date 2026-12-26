// SPDX-License-Identifier: Apache-2.0
package main

import (
	"os"
	"path/filepath"
	"strings"
)

// Test-only sessions use the same state transitions as real clients.
// No simulated success or fabricated provider identity.
func simulate(entry, body string, args ...string) out {
	return channelAt(filepath.Dir(filepath.Dir(entry)), entry, args, strings.NewReader(body))
}
func expectDeny(entry, want string, args ...string) {
	x := try(func() out { return simulate(entry, "演示正文", args...) })
	require(x["ok"] == false && x["code"] == want, "DEMO", "演示未观察到预期拒绝，已停止。")
}
func demo() out {
	tmp, e := filepath.EvalSymlinks(os.TempDir())
	check(e)
	dir, e := os.MkdirTemp(tmp, "xs-offline-")
	check(e)
	original, e := os.Lstat(dir)
	check(e)
	defer func() {
		current, err := os.Lstat(dir)
		require(err == nil && os.SameFile(original, current), "CLEANUP", "临时位置已变化，清理未核实。")
		require(os.RemoveAll(dir) == nil, "CLEANUP", "临时资料清理未核实。")
	}()
	a, b := dir+"/甲", dir+"/乙"
	left := initialize(a, version, true, nil)
	right := initialize(b, version, true, nil)
	require(left["id"] != right["id"], "DEMO", "实例身份冲突。")
	grant := func(p string) string {
		return actions(p, true, func(v *instance) out {
			return v.grant("local-test", []string{"memory:r", "memory:w", "result:r", "result:w"}, 300, false, true)
		})["entry"].(string)
	}
	x, y := grant(a), grant(b)
	phrase := "先说结论，再给两步。代号 " + randomID()[:8]
	simulate(x, phrase, "put", "memory", "style", "--at", "0", "--confirm")
	first := simulate(x, "", "get", "memory", "style")
	require(first["text"] == phrase && first["revision"] == 1, "DEMO", "记忆回读未通过。")
	expectDeny(y, "MISSING", "get", "memory", "style")
	simulate(y, "只给一句话", "put", "memory", "style", "--at", "0", "--confirm")
	require(simulate(x, "", "get", "memory", "style")["text"] == phrase && simulate(y, "", "get", "memory", "style")["text"] == "只给一句话", "DEMO", "实例隔离未通过。")
	result := "浇水已安排。\n1. 查看土壤。\n2. 按需浇水。"
	simulate(x, result, "put", "result", "plant", "--at", "0", "--confirm")
	card := simulate(x, "", "get", "result", "plant")
	require(card["text"] == result && card["revision"] == 1, "DEMO", "成果回读未通过。")
	simulate(x, "", "undo", "result", "plant", "--at", "1", "--confirm")
	expectDeny(x, "MISSING", "get", "result", "plant")
	undoLog := simulate(x, "", "history", "result", "plant")["history"].([]out)
	require(len(undoLog) == 2 && undoLog[1]["action"] == "undo" && undoLog[1]["present"] == false && simulate(x, "", "get", "memory", "style")["text"] == phrase, "DEMO", "撤回后核对未通过。")
	actions(a, true, func(v *instance) out { return v.revoke("local-test") })
	expectDeny(x, "DENIED", "get", "memory", "style")
	expectDeny(x, "DENIED", "put", "memory", "style", "--at", "1", "--confirm")
	require(simulate(y, "", "get", "memory", "style")["text"] == "只给一句话", "DEMO", "另一实例的许可受影响。")
	archive := dir + "/test.xsbackup"
	actions(a, false, func(v *instance) out { return v.backup(archive, true) })
	restored := restore(dir+"/恢复", archive, version, "", true)
	require(restored["id"] != left["id"] && len(restored["permissions"].(out)) == 0, "DEMO", "恢复身份或权限检查失败。")
	return out{"version": version, "scope": "synthetic_local_only", "source": left["id"], "other": right["id"], "restored": restored["id"], "memory": first["text"], "memory_revision": first["revision"], "result": card["text"], "result_revision": card["revision"], "undo": "MISSING", "read_after_revoke": "DENIED", "write_after_revoke": "DENIED", "restored_grants": 0, "assistant_test": false}
}

// Every preparation step uses the same open directory and exclusive lock.
// Seed data is fixed synthetic input, never a separate login or live grant.
func trial(target, client string) out {
	require(validClient.MatchString(client) && client != "seed", "REQUEST", "请选择有效的助手代号。")
	return initializeTarget(target, version, true, nil, true, func(v *instance) out {
		return v.startTrial(client, nil)
	})
}
func (v *instance) startTrial(client string, afterGrant func()) out {
	require(v.gate.Serial == 0 && len(v.gate.Grants) == 0 && !v.has("Private/Trial.xs"), "EXISTS", "只允许在本次现场创建的空白实例准备试用。")
	v.recheck()
	code := "风铃-" + randomID()[:12]
	ref := channelRef("fixture-" + randomID())
	seed := func(kind, key, value string) {
		b := v.book(kind)
		require(len(b.Entries) == 0, "EXISTS", "测试资料已存在，已停止。")
		b.Entries[key] = []Change{{Rev: 1, At: clock(), Client: "seed", Channel: ref, Action: "put", Value: value, Source: "caller_declared_confirmation", Present: true}}
		validateBook(b, v.owner.ID, kind)
		v.writeChecked(bookPath(kind), sealed(b), 0600, true, v.recheck)
		history := v.book(kind).Entries[key]
		require(len(history) == 1 && history[0].Value == value, "VERIFY", "测试资料回读未通过。")
	}
	seed("memory", "style", "每次先给结论，接着分两步说明。核对代号为"+code)
	seed("task", "plant", "周末要给阳台的花浇水。花盆已选好，下一步先检查土壤，再按干湿浇水。")
	who := v.owner.ID
	hash := textHash([]byte(code))
	staged := ""
	defer func() {
		if failure := recover(); failure != nil {
			if staged != "" {
				checked := try(func() out {
					v.gate = v.loadGate()
					v.recheck()
					require(v.owner.ID == who, "CHANGED", "现场测试实例身份变化。")
					g, ok := v.gate.Grants[client]
					if ok && g.Folder == staged && g.Revoked == 0 {
						v.revoke(client)
					}
					return out{}
				})
				if checked["ok"] != true {
					deny("PENDING_CHECK", "无法核对现场许可，请恢复原盘后用菜单 3、4 核对并撤权。")
				}
			}
			panic(failure)
		}
	}()
	// No usable grant is committed until all trial files are readable.
	g := v.issue(client, []string{"memory:r", "memory:w", "task:r", "result:r", "result:w"}, 1800, false, true, func(g Grant) {
		staged = g.Folder
		rec := Trial{who, client, hash, g.Folder}
		v.write("Private/Trial.xs", sealed(rec), 0600, false)
		var back Trial
		unseal(v.read("Private/Trial.xs"), &back)
		require(rec == back, "VERIFY", "现场凭据回读不符。")
	})
	if afterGrant != nil {
		afterGrant()
	}
	v.recheck()
	v.entry(client, staged)
	g["challenge_sha256"] = hash
	g["path"] = v.path
	g["scope"] = "synthetic_trial"
	g["status"] = "ready_for_test"
	return g
}
