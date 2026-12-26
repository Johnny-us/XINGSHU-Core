// SPDX-License-Identifier: Apache-2.0
// Explicit local paths, single-directory locks and bounded atomic file I/O.
// No network clients, process launchers, package managers or hidden config.
package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"
)

const limit = 16 << 20

type out = map[string]any
type failure struct{ Code, Message string }

func (f failure) Error() string { return f.Code }
func deny(code, reason string)  { panic(failure{code, reason}) }
func require(ok bool, code, why string) {
	if !ok {
		deny(code, why)
	}
}
func check(e error) {
	if e == nil {
		return
	}
	switch {
	case errors.Is(e, os.ErrPermission), errors.Is(e, syscall.EROFS):
		deny("PERMISSION", "系统拒绝了访问。请核对所选文件夹及读写权限，无需开启完全磁盘访问。")
	case errors.Is(e, os.ErrExist):
		deny("EXISTS", "目标已经存在。请先核对原件，保留原件并选择新名称。")
	case errors.Is(e, os.ErrNotExist), errors.Is(e, syscall.ENOTDIR):
		deny("UNAVAILABLE", "目录、磁盘或必要文件不可用。请连接原存储并复核原位置，不补建替代库。")
	default:
		deny("IO", "无法完成读写或核验。结果待核，请先重查状态和版本，切勿直接重试。")
	}
}
func try(run func() out) (res out) {
	defer func() {
		if v := recover(); v != nil {
			f, ok := v.(failure)
			if !ok {
				f = failure{"STOP", "发生意外，已停止。请先核对磁盘、版本和已有记录。"}
			}
			res = out{"ok": false, "code": f.Code, "message": f.Message}
		}
	}()
	res = run()
	res["ok"] = true
	return
}
func textHash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func randomID() string {
	var b [16]byte
	_, e := rand.Read(b[:])
	check(e)
	return hex.EncodeToString(b[:])
}
func asJSON(v any) []byte { b, e := json.Marshal(v); check(e); return b }
func sealed(v any) []byte { b := asJSON(v); return append([]byte("XS1 "+textHash(b)+"\n"), b...) }
func unseal(b []byte, v any) {
	// Exact canonical round trip rejects extra fields, duplicates and trailing data.
	require(len(b) > 69 && bytes.Equal(b[:4], []byte("XS1 ")) && b[68] == '\n' &&
		textHash(b[69:]) == string(b[4:68]) && json.Unmarshal(b[69:], v) == nil && bytes.Equal(b[69:], asJSON(v)),
		"INTEGRITY", "文件损坏或格式不匹配。请保留原件，检查版本和已核验的备份。")
}
func pathOK(s string) bool {
	return utf8.ValidString(s) && s != "" && !strings.Contains(s, "\\") && !strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.In(r, unicode.Cf) })
}
func explicit(s string) string {
	require(pathOK(s), "PATH", "请选择本机真实目录，不接受控制符或空路径。")
	if s == "." {
		p, e := os.Getwd()
		check(e)
		s = p
	}
	if strings.HasPrefix(s, "~/") {
		h, e := os.UserHomeDir()
		check(e)
		s = h + s[1:]
	}
	s = strings.TrimRight(s, "/")
	require(filepath.IsAbs(s) && filepath.Clean(s) == s && s != "/", "PATH", "请提供完整位置，禁止上跳、重复分隔符或系统根目录。")
	return s
}
func inode(i os.FileInfo) *syscall.Stat_t { return i.Sys().(*syscall.Stat_t) }
func owned(i os.FileInfo) bool            { return inode(i).Uid == uint32(os.Geteuid()) }
func fileOK(i os.FileInfo) bool           { return i.Mode().IsRegular() && inode(i).Nlink == 1 }
func isDir(i os.FileInfo) bool            { return i.IsDir() && i.Mode()&os.ModeSymlink == 0 }
func noAlias(p string) {
	for q := p; q != "/"; q = filepath.Dir(q) {
		i, e := os.Lstat(q)
		check(e)
		require(isDir(i), "PATH", "路径含替身、符号链接或非目录。请选择真实文件夹。")
	}
}
func exists(p string) bool {
	_, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return false
	}
	check(e)
	return true
}
func overlap(a, b string) bool {
	return a == b || strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}
func exePath() string { p, e := os.Executable(); check(e); return explicit(p) }
func exeDir() string  { return filepath.Dir(exePath()) }
func parentGuard(path string) {
	// Check only explicitly selected ancestors. Do not scan a home directory.
	noAlias(filepath.Dir(path))
	for q := filepath.Dir(path); q != "/"; q = filepath.Dir(q) {
		for _, name := range []string{"XINGSHU_ROOT.md", "CORE_MANIFEST.yaml", ".git", ".xs-kit", "CORE_BINDING.md", "ACCESS.md"} {
			if exists(filepath.Join(q, name)) {
				deny("BOUNDARY", "不能放在公开包、版本库、另一实例或助手入口内。请换到独立的本机目录。")
			}
		}
		base := strings.ToLower(filepath.Base(q))
		if base == "cloudstorage" || base == "mobile documents" || base == "dropbox" || strings.HasPrefix(base, "onedrive") || strings.HasPrefix(base, "googledrive-") {
			deny("SYNC", "请改用不自动同步的本机目录。")
		}
	}
}
func folderGuard(path string) {
	parentGuard(path)
	require(!overlap(path, exeDir()), "BOUNDARY", "请将私人资料与程序分开放置。")
}
func checkDestination(p string) {
	dir, e := os.Open(filepath.Dir(p))
	check(e)
	defer dir.Close()
	require(localDisk(int(dir.Fd())), "STORAGE", "目标不属于本地磁盘。未创建文件。")
	persistentPath(int(dir.Fd()))
}
func directoryEmpty(p string) bool {
	f, e := os.Open(p)
	check(e)
	defer f.Close()
	_, e = f.Readdirnames(1)
	if errors.Is(e, io.EOF) {
		return true
	}
	check(e)
	return false
}

type disk struct {
	private  bool
	path     string
	root     *os.Root
	handle   *os.File
	identity os.FileInfo
}

func openDisk(p string, write bool) *disk {
	noAlias(p)
	r, e := os.OpenRoot(p)
	check(e)
	done := false
	defer func() {
		if !done {
			r.Close()
		}
	}()
	h, e := r.Open(".")
	check(e)
	defer func() {
		if !done {
			h.Close()
		}
	}()
	require(localDisk(int(h.Fd())), "STORAGE", "请选本机磁盘。此版本不支持网络挂载。")
	lock := syscall.LOCK_SH
	if write {
		lock = syscall.LOCK_EX
	}
	require(syscall.Flock(int(h.Fd()), lock|syscall.LOCK_NB) == nil, "BUSY", "另一个操作正在进行或磁盘不支持锁。请等待操作结束，重新检查。")
	i, e := h.Stat()
	check(e)
	require(owned(i), "OWNER", "当前系统用户不是这个目录的所有者，已停止。")
	d := &disk{false, p, r, h, i}
	d.verify()
	done = true
	return d
}
func (d *disk) close() { d.handle.Close(); d.root.Close() }
func (d *disk) verify() {
	if d.private {
		parentGuard(d.path)
		require(!d.has(".git") && !d.has("CORE_MANIFEST.yaml") && !d.has(".xs-kit"), "BOUNDARY", "私人目录已成版本库或程序目录，停止访问。")
	}
	noAlias(d.path)
	i, e := os.Lstat(d.path)
	check(e)
	require(os.SameFile(i, d.identity) && owned(i), "DISCONNECTED", "位置或磁盘已变化。请重新连回原件再核验。")
}
func (d *disk) binding() string {
	// The actual folder object and the selected path are both required.
	path, vol := persistentPath(int(d.handle.Fd()))
	return textHash([]byte(fmt.Sprintf("%x/%d/%s", vol, inode(d.identity).Ino, path)))
}
func (d *disk) stat(name string) os.FileInfo {
	i, e := d.root.Lstat(name)
	check(e)
	require(owned(i) && inode(i).Dev == inode(d.identity).Dev, "OWNER", "所有者或所在磁盘不匹配。")
	return i
}
func (d *disk) has(name string) bool {
	_, e := d.root.Lstat(name)
	if os.IsNotExist(e) {
		return false
	}
	check(e)
	return true
}
func (d *disk) parents(name string) {
	require(filepath.IsLocal(name) && filepath.Clean(name) == name && name != ".", "PATH", "位置不合法。")
	for q := filepath.Dir(name); q != "."; q = filepath.Dir(q) {
		require(isDir(d.stat(q)), "LINK", "子目录存在链接或类型不匹配。")
	}
}
func (d *disk) read(name string) []byte {
	d.parents(name)
	before := d.stat(name)
	require(fileOK(before) && before.Size() <= limit, "FILE", "文件不是独立的普通文件、存在链接或过大。")
	h, e := d.root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	check(e)
	defer h.Close()
	opened, e := h.Stat()
	check(e)
	require(fileOK(opened) && os.SameFile(opened, before), "CHANGED", "文件在读取前变化，已中止。")
	b, e := io.ReadAll(io.LimitReader(h, limit+1))
	check(e)
	after := d.stat(name)
	d.parents(name)
	require(os.SameFile(after, before) && fileOK(after) && int64(len(b)) == before.Size() && after.Size() == before.Size() && after.ModTime() == before.ModTime(), "CHANGED", "读取中发生变化，不返回片段。")
	return b
}
func (d *disk) mkdir(name string) {
	d.verify()
	d.parents(name)
	check(d.root.Mkdir(name, 0700))
}
func pendingOnError() {
	if x := recover(); x != nil {
		deny("PENDING_CHECK", "提交可能已经生效，尚未核实。先核对当前授权、条目历史或目标文件，不要重复提交。")
	}
}
func (d *disk) write(name string, b []byte, mode os.FileMode, replace bool) {
	d.writeChecked(name, b, mode, replace, nil)
}

// Content is staged and synced before the final consent check. A failed
// check removes only our uncommitted temporary file and leaves the original.
func (d *disk) writeChecked(name string, b []byte, mode os.FileMode, replace bool, beforeCommit func()) {
	require(len(b) <= limit, "LIMIT", "单个文件超过 16 MiB，已停止。")
	d.verify()
	d.parents(name)
	var origin os.FileInfo
	if replace {
		origin = d.stat(name)
		require(fileOK(origin), "LINK", "原文件不安全，未替换。")
		require(origin.Mode().Perm()&0200 != 0, "PERMISSION", "原文件为只读，已保留。")
	} else {
		require(!d.has(name), "EXISTS", "已有同名文件，已保留原件。")
	}
	tmp := filepath.Join(filepath.Dir(name), ".pending-"+randomID())
	h, e := d.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, mode)
	check(e)
	pending := true
	defer func() {
		h.Close()
		if pending {
			d.root.Remove(tmp)
		}
	}()
	_, e = h.Write(b)
	check(e)
	check(h.Sync())
	check(h.Close())
	d.verify()
	d.parents(name)
	dir, e := d.root.Open(filepath.Dir(name))
	check(e)
	defer dir.Close()
	if replace {
		now := d.stat(name)
		require(os.SameFile(origin, now) && origin.Size() == now.Size() && origin.ModTime() == now.ModTime() && fileOK(now), "CHANGED", "原文件已变化，未替换。")
		require(now.Mode().Perm()&0200 != 0, "PERMISSION", "原文件已变为只读，提交停止。")
		if beforeCommit != nil {
			beforeCommit()
		}
		check(d.root.Rename(tmp, name))
	} else {
		createOnly(dir, filepath.Base(tmp), filepath.Base(name))
	}
	pending = false
	defer pendingOnError()
	check(dir.Sync())
	d.verify()
	require(bytes.Equal(d.read(name), b), "VERIFY", "提交后回读不一致，停止并保留现场。")
}
func externalRead(p string) []byte {
	p = explicit(p)
	d := openDisk(filepath.Dir(p), false)
	defer d.close()
	b := d.read(filepath.Base(p))
	d.verify()
	return b
}
func writeNew(p string, b []byte) {
	p = explicit(p)
	folderGuard(p)
	d := openDisk(filepath.Dir(p), true)
	defer d.close()
	d.write(filepath.Base(p), b, 0600, false)
}
