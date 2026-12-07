package research

import "testing"

// TestCanonicalGoldenResearchUnchanged 是 V3 M1 设计 §8.1 T1 行对「5 条研究
// golden 逐字节不变」的命名钉子。它直接复用 TestGoldenVectors 的夹具与期望值
// （单一真相），不复制任何字面量：任何一条漂移都会在两个名字上同时红。
func TestCanonicalGoldenResearchUnchanged(t *testing.T) {
	TestGoldenVectors(t)
}
