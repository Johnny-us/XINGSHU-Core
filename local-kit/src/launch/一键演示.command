#!/bin/sh
set -eu
PATH=/usr/bin:/bin
unset CDPATH
export PATH
cd -P "$(dirname "$0")"
if [ ! -x ./xs ]; then
    printf '\n缺少可运行的 xs。请核对完整原包，参阅《使用说明》第 10 节。求助前遮住个人路径。按回车退出。'
    read -r unused || :
    exit 3
fi
if ./xs demo-text; then
    printf '\n按回车退出。'
    read -r unused || :
else
    printf '\n试跑未完成。请保留上方错误提示，按回车退出。'
    read -r unused || :
    exit 3
fi
