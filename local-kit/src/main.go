// SPDX-License-Identifier: Apache-2.0
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func suggested() string       { h, e := os.UserHomeDir(); check(e); return filepath.Join(h, "我的星枢") }
func confirmed(s string) bool { return s == "--confirm" }
func command(a []string) out {
	require(len(a) > 0, "USAGE", "双击「启动星枢」，或使用 ./xs inspect 核对位置。")
	if a[0] == "channel" {
		return channel(a[1:])
	}
	if a[0] == "version" {
		exact(a, 1)
		return out{"version": version, "commit": commit, "schema": schema, "stage": releaseStage, "public_baseline": commit, "source_tag": "v" + version}
	}
	if a[0] == "status" || a[0] == "rules" {
		exact(a, 2)
		return actions(a[1], false, func(v *instance) out {
			if a[0] == "rules" {
				return v.rules()
			}
			return v.status()
		})
	}
	checkKit()
	switch a[0] {
	case "discover":
		exact(a, 3)
		require(confirmed(a[2]), "CONSENT", "只核对所选文件夹下一层，需要确认。")
		return discover(a[1])
	case "check-trial":
		exact(a, 3)
		require(confirmed(a[2]), "CONSENT", "请确认核对本次测试记录。")
		return checkTrial(a[1])
	case "inspect":
		if len(a) == 1 {
			return inspect(suggested())
		}
		return listRoots(a[1:])
	case "init":
		exact(a, 5)
		return initialize(a[1], a[3], a[2] == "--adopt" && confirmed(a[4]), nil)
	case "grant":
		require(len(a) == 6 || len(a) == 8, "USAGE", "需提供目标、助手、范围、有效秒数和确认。")
		once := len(a) == 8
		key := ""
		if once {
			key = a[6]
			require(a[5] == "--once", "USAGE", "一次许可参数有误。")
		}
		return actions(a[1], true, func(v *instance) out {
			return v.grant(a[2], strings.Split(a[3], ","), number(a[4]), once, confirmed(a[len(a)-1]), key)
		})
	case "revoke":
		exact(a, 4)
		require(confirmed(a[3]), "CONSENT", "需明确确认撤销对象。")
		return actions(a[1], true, func(v *instance) out { return v.revoke(a[2]) })
	case "entry":
		exact(a, 3)
		return actions(a[1], false, func(v *instance) out {
			g := v.gate.Grants[a[2]]
			v.entry(a[2], g.Folder)
			v.recheck()
			require(g.active(), "EXPIRED", "许可已过期，停止交付。")
			return out{"entry": filepath.Join(v.path, "Access", g.Folder), "id": v.owner.ID, "client": a[2], "until": moment(g.Until), "only_key": g.OnlyKey}
		})
	case "backup":
		exact(a, 4)
		return actions(a[1], false, func(v *instance) out { return v.backup(a[2], confirmed(a[3])) })
	case "export-for":
		exact(a, 5)
		return actions(a[1], false, func(v *instance) out {
			return v.export(a[2], confirmed(a[4]), a[3])
		})
	case "verify-backup":
		exact(a, 3)
		require(confirmed(a[2]), "CONSENT", "核对备份需所有者同意。")
		s, digest := readSnapshot(a[1])
		return out{"id": s.ID, "version": s.Version, "reader_version": s.Version, "format": s.Format, "time": moment(s.At), "status": "integrity_checked", "authentication": "not_proven", "sha256": digest}
	case "restore":
		require(len(a) == 6 || len(a) == 8, "USAGE", "请指明备份、新位置和采用版本。")
		from := ""
		if len(a) == 8 {
			require(a[5] == "--from" && a[6] != "", "VERSION", "需要指定来源版本。")
			from = a[6]
		}
		return restore(a[2], a[1], a[4], from, a[3] == "--adopt" && confirmed(a[len(a)-1]))
	case "demo", "demo-text":
		exact(a, 1)
		return demo()
	case "trial":
		exact(a, 4)
		require(confirmed(a[3]), "CONSENT", "只在全新位置创建演示资料，需要确认。")
		return trial(a[1], a[2])
	}
	deny("USAGE", "没有这项操作，请查看安装包中的说明。")
	return nil
}
func main() {
	syscall.Umask(0077)
	if len(os.Args) == 1 || len(os.Args) == 2 && os.Args[1] == "menu" {
		menu()
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "kit-guide" {
		fmt.Print(bind(string(asset("START.md"))))
		return
	}
	res := execute(os.Args[1:])
	if len(os.Args) == 2 && os.Args[1] == "demo-text" && res["ok"] == true {
		presentDemo(res)
	} else {
		fmt.Println(string(asJSON(res)))
	}
	if res["ok"] != true {
		os.Exit(3)
	}
}
