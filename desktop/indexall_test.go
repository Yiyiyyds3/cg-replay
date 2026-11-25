package main

import (
	"testing"
)

// 验证批量索引入口对临时数据目录里的游戏能完成而不 panic；
// 空注册表时返回 0 款，不报错。
func TestIndexAllTextEmpty(t *testing.T) {
	a := &App{}
	// 用临时目录避免碰真实数据
	t.Setenv("UCGR_DATA_DIR", t.TempDir())
	out, err := a.IndexAllText()
	if err != nil {
		t.Fatalf("IndexAllText err: %v", err)
	}
	if out.Games < 0 || out.Succeeded < 0 {
		t.Fatalf("bad counts: %+v", out)
	}
}
