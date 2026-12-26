// SPDX-License-Identifier: Apache-2.0
package main

// Sent only with a foreground call. The executable never fetches a chat,
// evaluates the user's intent, or claims a notice has reached the user.
const reminder = "入口复查｜兼顾原问题。只检查近期可见且获准的上下文，辨别长期约定、习惯、思路、方法、构思和管理事项。按含义查重、分类，获准才改唯一正本。每次提交后另行读取，核对条目、版本与正文。匹配才在最终答复中逐项另起一行写明事项、状态（新增、修订或仅存候选，未实施）、唯一位置（类别/标识和版本）。简答也要告知。无变化说明依据。无权、冲突或失败说明受阻原因。已提交待核时只复核，不重写。严格格式优先，仅在获准的独立可见处说明，否则告知待核。"

func remind(op string, r out) {
	switch op {
	case "inspect", "discover", "init", "channel", "status", "rules", "entry":
		if reminder != "" {
			r["review_prompt"] = reminder
		}
	}
}

// A write response alone cannot demonstrate the assistant's second read.
// Never emit a claim about semantic agreement or the user's final answer.
func recordReceipt(args []string, r out) {
	if len(args) < 2 || args[0] != "channel" || (args[1] != "put" && args[1] != "undo") {
		return
	}
	if r["ok"] == true {
		r["verification_scope"] = "internal_readback"
		r["write_state"] = "committed"
		r["next"] = "另行执行 get，核对同一实例、类别、标识、修订号、正文和摘要。撤回后如无当前值，须再查 history。未核实前不要宣称已保存，也不要重写。"
		return
	}
	switch r["code"] {
	case "PENDING_CHECK":
		// A channel record write only reaches this failure after rename.
		r["write_state"] = "committed_pending_check"
		r["message"] = "已提交待核。未能确认最后版本，请恢复原入口后只读核对当前值和历史，不要重写。"
	case "IO", "STOP":
		r["write_state"] = "unknown"
		r["next"] = "提交结果不明，先核对原件，不要重写。"
	default:
		r["write_state"] = "not_submitted"
	}
}

// Track the last point at which a record replacement cannot yet have
// happened. A failure in the rename itself remains conservatively unknown.
type recordProgress struct{ replacing bool }

func (p *recordProgress) classify() {
	if x := recover(); x != nil {
		if e, ok := x.(failure); ok && e.Code == "IO" && !p.replacing {
			deny("PRE_COMMIT_IO", "写入准备期间发生读写错误，记录未提交。请核对位置、可用空间、权限和原件，不要直接重试。")
		}
		panic(x)
	}
}

func execute(args []string) out {
	r := try(func() out { return command(args) })
	if len(args) > 0 {
		remind(args[0], r)
		recordReceipt(args, r)
	}
	return r
}
