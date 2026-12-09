package main

import (
	"strings"
	"testing"
)

// 在非 Git 仓库目录下，命令应进入 commit 流程并因"不是 Git 仓库"报错，
// 以此验证命令分发结果（而不是停留在打印帮助）。
func assertRoutesToCommit(t *testing.T, args []string) {
	t.Helper()
	t.Chdir(t.TempDir())

	err := run(args)
	if err == nil {
		t.Fatalf("args=%v: 非 Git 仓库中应返回错误", args)
	}
	if !strings.Contains(err.Error(), "Git 仓库") {
		t.Errorf("args=%v: 错误应来自 commit 流程，实际: %v", args, err)
	}
}

func TestRun_BareArgs_RoutesToCommit(t *testing.T) {
	assertRoutesToCommit(t, nil)
}

func TestRun_AliasC_RoutesToCommit(t *testing.T) {
	assertRoutesToCommit(t, []string{"c"})
}

func TestRun_FlagsOnly_RoutesToCommit(t *testing.T) {
	assertRoutesToCommit(t, []string{"--hint", "hotfix"})
}

func TestRun_ExplicitCommit_RoutesToCommit(t *testing.T) {
	assertRoutesToCommit(t, []string{"commit"})
}

func TestRun_HelpCommands_ReturnNil(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"--help"}, {"-h"}} {
		if err := run(args); err != nil {
			t.Errorf("args=%v: 帮助命令不应报错，实际: %v", args, err)
		}
	}
}

func TestRun_CommitHelp_ReturnsNil(t *testing.T) {
	if err := run([]string{"c", "--help"}); err != nil {
		t.Errorf("c --help 不应报错，实际: %v", err)
	}
}

func TestRun_UnknownCommand_ReturnsError(t *testing.T) {
	err := run([]string{"nope"})
	if err == nil {
		t.Fatal("未知命令应返回错误")
	}
	if !strings.Contains(err.Error(), "未知命令") {
		t.Errorf("错误信息应包含'未知命令'，实际: %v", err)
	}
}
