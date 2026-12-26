// SPDX-License-Identifier: Apache-2.0
//go:build darwin && cgo

package main

/*
#include <stdio.h>
#include <stdlib.h>
#include <sys/mount.h>
#include <errno.h>
#include <fcntl.h>
#include <stddef.h>
#include <unistd.h>
#include <sys/attr.h>
#include <sys/param.h>
#include <string.h>

static int xs_identity(int fd, char *path, unsigned char *volume) {
    if (fcntl(fd, F_GETPATH, path) != 0) return errno;
    struct attrlist a = {0};
    a.bitmapcount = ATTR_BIT_MAP_COUNT;
    a.volattr = ATTR_VOL_INFO | ATTR_VOL_UUID;
    struct { uint32_t len; unsigned char uuid[16]; } m = {0};
    if (fgetattrlist(fd, &a, &m, sizeof(m), 0) != 0) return errno;
    if (m.len!=sizeof(m)) return EIO;
    memcpy(volume,m.uuid,sizeof(m.uuid));
    return 0;
}
static int xs_exclusive(int parent, const char *from, const char *to) {
    if (renameatx_np(parent, from, parent, to, RENAME_EXCL)==0) return 0;
    return errno;
}
*/
import "C"
import (
	"os"
	"syscall"
	"unsafe"
)

func createOnly(parent *os.File, from, to string) {
	a, b := C.CString(from), C.CString(to)
	defer C.free(unsafe.Pointer(a))
	defer C.free(unsafe.Pointer(b))
	if code := C.xs_exclusive(C.int(parent.Fd()), a, b); code != 0 {
		check(syscall.Errno(code))
	}
}

// Device numbers can change after an eject or restart. Use the persistent
// volume UUID, physical directory name and file ID, with no serial number.
func persistentPath(fd int) (string, [16]byte) {
	var path [C.MAXPATHLEN]C.char
	var volume [16]byte
	code := C.xs_identity(C.int(fd), &path[0], (*C.uchar)(unsafe.Pointer(&volume[0])))
	require(code == 0 && volume != [16]byte{}, "STORAGE", "本机磁盘不支持稳定的目录识别。请用原存储或本地 APFS 磁盘。")
	return C.GoString(&path[0]), volume
}
func localDisk(fd int) bool {
	var s syscall.Statfs_t
	check(syscall.Fstatfs(fd, &s))
	return s.Flags&uint32(C.MNT_LOCAL) != 0
}
