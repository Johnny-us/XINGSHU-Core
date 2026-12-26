// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var selected, selectedID, lastTrial string
var reader = bufio.NewReader(os.Stdin)

func ask(label string) string { return strings.TrimSpace(readLine(label)) }
func readLine(label string) string {
	fmt.Print(label + "  › ")
	line, e := reader.ReadString('\n')
	if e != nil {
		deny("END", "输入已结束，未执行待确认事项。")
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
}
func yes(label string) {
	require(ask(label+"\n输入 1 确认，直接回车取消") == "1", "CANCEL", "已取消，没有执行这一步。")
}
func location(label, def string) string {
	if def != "" {
		fmt.Println("  默认位置  " + def)
		label += "，直接回车用默认位置"
	}
	p := readLine(label)
	require(p == strings.TrimSpace(p), "PATH", "路径两端有空白，请用访达复制完整位置。未选择目录。")
	if p == "" {
		p = def
	}
	if len(p) >= 2 && ((p[0] == '\'' && p[len(p)-1] == '\'') || (p[0] == '"' && p[len(p)-1] == '"')) {
		p = p[1 : len(p)-1]
	}
	p = strings.ReplaceAll(p, "\\ ", " ")
	return explicit(p)
}
func chooseClient() string {
	switch ask("选择助手    1  Codex（命令行）    2  ChatGPT（本机待验证）    3  其他本地助手（待验证）") {
	case "1":
		return "codex"
	case "2":
		return "chatgpt"
	case "3":
		s := ask("输入一个小写英文代号，可带数字或短横线，最多 24 个字符")
		require(validClient.MatchString(s), "CLIENT", "助手代号不符合要求。")
		return s
	}
	deny("CANCEL", "未选择助手。")
	return ""
}
func showGrant(r out) {
	fmt.Printf("\n  助手  %s     授权截至  %s\n", r["client"], localTime(r["until"].(string)))
	fmt.Println("  请选择下方这一整个文件夹作为该助手的工作目录")
	fmt.Printf("\n  %s\n\n", r["entry"])
	fmt.Println("  在新对话中说「我要接入星枢」。请确认它实际读到了许可和规则。")
	fmt.Println("  此处显示的是星枢许可。文件夹即使还在，许可也可能已失效。助手能否使用，需要另测。")
	fmt.Println("  首次查许可就会调用上两级同一实例的程序。请仅核对这个实例，不要开放整个个人目录。")
	if key, ok := r["only_key"].(string); ok && key != "" {
		fmt.Println("  单次许可只可成功取回 " + key + " 一次。读取会消耗许可，需要允许更新本实例的许可记录。")
	}
}
func localTime(s string) string {
	t, e := time.Parse(time.RFC3339Nano, s)
	check(e)
	return t.Local().Format("2006-01-02 15:04:05 MST")
}
func pretty(ss []string) string {
	r := strings.NewReplacer("knowledge", "知识", "memory", "记忆", "result", "成果", "task", "任务", ":r", "可读", ":w", "可写")
	return r.Replace(strings.Join(ss, "、"))
}
func showStatus(x out) {
	if x["status"] == "local_instance" {
		if selected == x["path"] && selectedID != "" && selectedID != x["id"] {
			deny("CHANGED", "所选位置的身份已发生变化，停止并重新核实。")
		}
		selected, selectedID = x["path"].(string), x["id"].(string)
	}
	fmt.Printf("\n  目录  %s\n  版本  %s     内置材料基线  %.8s\n", x["path"], version, commit)
	if x["status"] == "not_initialized" {
		fmt.Println("  尚未建立。没有写入资料。")
		return
	}
	fmt.Printf("  编号  %s\n  状态  本地版 · 已核对根和规则 · 客户端实测另计\n", x["id"])
	g := x["permissions"].(out)
	if len(g) == 0 {
		fmt.Println("  尚未授权任何助手。")
		return
	}
	clients := []string{}
	for c := range g {
		clients = append(clients, c)
	}
	sort.Strings(clients)
	for _, c := range clients {
		p := g[c].(out)
		word := map[string]string{"authorized": "已授权", "expired": "已过期", "revoked": "已撤销"}[p["state"].(string)]
		if p["once"] == true {
			word += " · 单次 " + p["only_key"].(string)
		}
		fmt.Printf("  %s  %s", c, word)
		if p["state"] == "authorized" {
			fmt.Printf("  %s  截至 %s", pretty(p["scopes"].([]string)), localTime(p["until"].(string)))
		}
		fmt.Println()
	}
}
func presentDemo(r out) {
	fmt.Printf("\n  星枢 · %s    本机试跑完成\n\n", version)
	fmt.Printf("  甲 %.10s    乙 %.10s   各自保存同名偏好，互不影响。\n", r["source"], r["other"])
	fmt.Printf("  甲的偏好回读（第 %d 版）    %s\n\n", r["memory_revision"], r["memory"])
	fmt.Printf("  保存后读回的示例成果（第 %d 版）\n", r["result_revision"])
	fmt.Println("  " + strings.ReplaceAll(r["result"].(string), "\n", "\n  "))
	fmt.Println("\n  ✓ 已撤回成果，再查没有当前值。")
	fmt.Println("  ✓ 已撤销许可，旧入口读和写都被拒绝。")
	fmt.Printf("  ✓ 已把备份恢复到新实例 %.10s，未继承任何授权。\n", r["restored"])
	fmt.Println("\n  本次只用临时测试资料，已清理。没有连接真实助手或验证账号。")
}
func menuStep(choice string) out {
	checkKit()
	if choice == "7" {
		r := demo()
		presentDemo(r)
		return r
	}
	if choice == "10" {
		p := location("现场测试实例的完整位置", lastTrial)
		yes("只核对 " + p + " 的测试记忆、成果及旧授权状态？")
		r := checkTrial(p)
		fmt.Printf("  目录  %s\n  编号  %s   助手  %s\n", p, r["id"], r["client"])
		selected, selectedID, lastTrial = p, r["id"].(string), p
		challengeLabel := "当前成果代号匹配"
		if r["result_recorded"] == false {
			challengeLabel = "尚无成果，代号待核"
		} else if r["result_present"] == false {
			challengeLabel = "撤回前成果代号匹配"
		}
		if r["sample_recorded"] == false && r["result_recorded"] == false {
			fmt.Println("  未见助手保存记录。")
		}
		labels := []string{"测试偏好已保存", challengeLabel, "该成果已撤回", "原入口已失效", "已明确撤权"}
		for i, key := range []string{"sample_saved", "challenge_matched", "result_undone", "original_entry_inactive", "revoked"} {
			word := "尚未核实"
			if r[key] == true {
				word = "已核实"
			} else if (i == 0 && r["sample_recorded"] == true) || (i == 1 && r["result_recorded"] == true) {
				word = "不符"
			}
			fmt.Printf("  %s    %s\n", word, labels[i])
		}
		fmt.Println("  只核对本机文件。助手身份、新会话读写顺序和撤权后实际拒绝要另查工具记录。")
		return r
	}
	if choice == "8" {
		c := chooseClient()
		t := filepath.Join(filepath.Dir(suggested()), "星枢试用-"+randomID()[:6])
		p := location("全新测试位置", t)
		yes("将在 " + p + " 建立 " + version + " 合成实例。\n仅给 " + c + " 30 分钟记忆与成果读写、任务只读。助手服务可能处理输入和返回内容，撤权不能收回已读内容。")
		r := trial(p, c)
		selected, selectedID, lastTrial = p, r["id"].(string), p
		fmt.Println("  测试位置  " + p)
		fmt.Println("  实例编号  " + selectedID)
		fmt.Println("  核对用摘要  " + r["challenge_sha256"].(string))
		showGrant(r)
		fmt.Println("  在所示文件夹开启新对话。先说 A，确认另行读回并告知位置，再开新对话说 B，核对后再说 C。")
		fmt.Println("  A  我确认长期记忆 sample 的正文为「清单先写日期」。请只保存这一条并回读。")
		fmt.Println("  B  另开新会话后说「读 style、sample 和任务 plant。按两条习惯做浇花卡，写今天的日期和核对代号。我确认保存为成果 plant 并回读。」")
		fmt.Println("  先用菜单 10 核对偏好和代号，再继续。")
		fmt.Println("  C  我确认只撤回成果 plant，请核对撤回后的状态和历史。")
		fmt.Println("  用菜单 4 撤权。请旧会话再读，另开新会话从原入口查许可。两次都应拒绝。\n  菜单 10 可查本机记录。另行核对实际命令，再解除客户端文件夹访问。")
		return r
	}
	if choice == "6" {
		f := location("请粘贴备份文件的完整位置", "")
		p := location("请粘贴一个尚不存在的新位置", "")
		yes("确认用 " + version + " 核对并恢复 " + f + " 到 " + p + " ？\n原件保留，恢复后所有助手都要重新授权。")
		snap := loadSnapshot(f)
		from := ""
		if snap.Version != version {
			require(snap.Version == previousVersion, "VERSION", "未验证这组版本的迁移。请先核对原安装包。")
			yes("这是供 " + snap.Version + " 使用的备份，来源编号 " + snap.ID + "。\n确认按 " + version + " 升级恢复到 " + p + "，保留原件且不继承授权？")
			from = snap.Version
		}
		r := applySnapshot(p, snap, version, from)
		showStatus(r)
		return r
	}
	require(contains([]string{"1", "2", "3", "4", "5", "9", "11"}, choice), "CHOICE", "请选择菜单中的数字。")
	def := selected
	if def == "" {
		def = suggested()
	}
	p := location("私人实例位置", def)
	s := inspect(p)
	showStatus(s)
	if choice == "1" {
		if s["status"] == "local_instance" {
			fmt.Println("  已有实例，原件保持不变。请用 2 授权或 9 查找已授权入口。")
			return s
		}
		yes("\n采用 " + version + "（" + commit[:8] + "），只在 " + p + " 建立私人资料夹？\n请先确定没有需要接续的旧库。默认不授权，不联网，不启动后台服务。")
		r := initialize(p, version, true, nil)
		showStatus(r)
		fmt.Println("  建库完成。可按 0 退出，需要助手时再用 2 单独授权。")
		return r
	}
	if choice == "3" {
		return s
	}
	require(s["status"] == "local_instance", "NO_ROOT", "请先核对一个已有实例。")
	if choice == "5" || choice == "11" {
		forVersion := version
		extra := ""
		if choice == "11" {
			forVersion = previousVersion
			extra = "-for-rc2"
			fmt.Println("  将另存专供 " + forVersion + " 回退的兼容备份，本机生成版本 " + version + "。请同时保留菜单 5 的本版备份。")
		}
		target := location("备份文件位置", p+extra+"-"+time.Now().Format("20060102-150405")+".xsbackup")
		yes("备份含四类资料及撤回历史的明文，保存到 " + target + " ？\n请使用受保护的位置。不会保存助手权限。")
		r := actions(p, false, func(v *instance) out {
			require(v.owner.ID == selectedID, "CHANGED", "目标已变化，未备份。")
			return v.export(target, true, forVersion)
		})
		fmt.Printf("  备份已回读。文件摘要  %s\n  位置  %s\n", r["sha256"], target)
		return r
	}
	client := chooseClient()
	if choice == "9" {
		r := command([]string{"entry", p, client})
		require(r["id"] == selectedID, "CHANGED", "目标已变化，请重新核对。")
		showGrant(r)
		return r
	}
	if choice == "4" {
		yes("当前目录 " + p + "  编号 " + selectedID[:10] + "\n撤销 " + client + " 在此实例上的当前许可？")
		r := actions(p, true, func(v *instance) out {
			require(v.owner.ID == selectedID, "CHANGED", "目标已变化，未执行本次撤销。请尽快核对。")
			return v.revoke(client)
		})
		fmt.Println(r["message"])
		return r
	}
	fmt.Println("  1  单次读取一条记忆，5 分钟内有效")
	fmt.Println("  2  只读记忆和任务，30 分钟")
	fmt.Println("  3  记忆和成果可读写，任务只读，30 分钟")
	fmt.Println("  4  自选范围，30 分钟")
	var rights []string
	onlyKey := ""
	once := false
	seconds := 1800
	switch ask("许可范围") {
	case "1":
		rights = []string{"memory:r"}
		seconds = 300
		onlyKey = ask("单次可读的记忆标识，直接回车选 style")
		if onlyKey == "" {
			onlyKey = "style"
		}
		require(validKey.MatchString(onlyKey), "KEY", "无效条目标识。")
		once = true
	case "2":
		rights = []string{"memory:r", "task:r"}
	case "3":
		rights = []string{"memory:r", "memory:w", "task:r", "result:r", "result:w"}
	case "4":
		for i, name := range []string{"记忆", "知识", "任务", "成果"} {
			act := ask(name + "    回车不开放    1  只读    2  可读写")
			require(act == "" || act == "1" || act == "2", "REQUEST", "输入无效，未更改授权。")
			if act != "" {
				rights = append(rights, kinds[i]+":r")
			}
			if act == "2" {
				rights = append(rights, kinds[i]+":w")
			}
		}
	default:
		deny("CANCEL", "未授权。")
	}
	checkScope(rights, once)
	extra := ""
	if once {
		extra = "，仅限 " + onlyKey
	}
	yes("当前目录 " + p + "  编号 " + selectedID[:10] + extra + "\n" + fmt.Sprintf("助手服务可能处理输入和返回内容。撤权不能收回已读内容。\n确认授权 %s 用于本地对话，范围为 %s，有效 %d 分钟？\n新许可会替换这个助手的旧许可。写入仍需逐条确认。用 4 随时撤销。", client, pretty(rights), seconds/60))
	r := actions(p, true, func(v *instance) out {
		require(v.owner.ID == selectedID, "CHANGED", "目标变化，未授权。")
		return v.grant(client, rights, seconds, once, true, onlyKey)
	})
	showGrant(r)
	return r
}
func menu() {
	fmt.Printf("\n  星 枢    XINGSHU Core %s    本地版\n", version)
	fmt.Println("  只处理选中的本地位置。不联网，不自动同步，不后台监听。")
	fmt.Println("  首次体验可选 7，想用自己的助手测试可选 8。")
	fmt.Println("  星枢只控制专用入口，请只向可信的助手开放必要文件夹。")
	for {
		fmt.Println("\n  1  建立或接续     2  给助手授权     3  检查状态")
		fmt.Println("  4  撤销授权       5  创建备份       6  恢复到新位置")
		fmt.Println("  7  离线试跑       8  助手现场测试   9  找到已授权入口")
		fmt.Println(" 10  核对现场记录  11  另存供 rc.2 回退    0  退出")
		s := try(func() out {
			v := ask("\n选择一项")
			if v == "0" || v == "" {
				return out{"quit": true}
			}
			return menuStep(v)
		})
		if s["quit"] == true || s["code"] == "END" {
			fmt.Println("  已退出菜单，已发许可继续到期。要提前停止请用 4 撤权、3 核对，并解除客户端的文件夹访问。")
			return
		}
		if s["ok"] == false {
			fmt.Printf("\n  %s  [%s]\n", s["message"], s["code"])
		}
	}
}
