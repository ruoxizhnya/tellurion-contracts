package frozen

// 冻结节形状的判据（V3 M2 T1b，`v0.28.0`）。
//
// 这里钉四件最容易悄悄失真的事：
//   - **两份复核是硬下限**：`review_refs < 2` 拒绝（投资 + 技术各一份）；
//   - **冻结集指纹**：字段序字母序 + `review_refs` 排副本，手写 canonical 串复算；
//   - **冻结节身份**：`freeze_id` 由 `set_hash + approved_by + approved_at` 派生；
//   - **身份不得自报**：`set_hash` / `freeze_id` 与复算值不一致一律拒。
//
// golden 的期望 hex 用手工 canonical 字符串独立复算，不经过被测函数。

import (
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

const (
	goldenSetHash  = "ae74ae8e08d893889f88c5a1a2bf67e03d9cd1553efb3f0f2a9641e21001f4fb"
	goldenFreezeID = "c76269dea16fe13d58cb10e8d5c90fce"
)

// goldenChampion 是一份最小合法冻结节（复核坐标已升序）。
func goldenChampion() Champion {
	return Champion{
		FreezeID:       goldenFreezeID,
		DefinitionHash: strings.Repeat("9", 64),
		ArtifactHash:   strings.Repeat("8", 64),
		VersionHash:    strings.Repeat("c", 64),
		ProtocolRef:    "orchestration.research/protocol/m2-t1b/v1",
		EvidenceID:     strings.Repeat("b", 32),
		EvidenceHash:   strings.Repeat("a", 64),
		ReviewRefs: []string{
			"report://analytics/m2/investment#1",
			"report://analytics/m2/technical#1",
		},
		ApprovedBy: "dave.approver",
		ApprovedAt: "2026-12-07T12:00:00Z",
		SetHash:    goldenSetHash,
	}
}

// TestChampionGolden 用手写 canonical 串核对 set_hash 与 freeze_id。
func TestChampionGolden(t *testing.T) {
	const wantSetCanonical = `{"approved_at":"2026-12-07T12:00:00Z","approved_by":"dave.approver","artifact_hash":"8888888888888888888888888888888888888888888888888888888888888888","definition_hash":"9999999999999999999999999999999999999999999999999999999999999999","evidence_hash":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","evidence_id":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","protocol_ref":"orchestration.research/protocol/m2-t1b/v1","review_refs":["report://analytics/m2/investment#1","report://analytics/m2/technical#1"],"version_hash":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"}`
	const wantIDCanonical = `{"approved_at":"2026-12-07T12:00:00Z","approved_by":"dave.approver","set_hash":"ae74ae8e08d893889f88c5a1a2bf67e03d9cd1553efb3f0f2a9641e21001f4fb"}`

	if got := canonical.Hash(frozenSetDomain, []byte(wantSetCanonical)); got != goldenSetHash {
		t.Fatalf("手工 canonical 串与期望 set_hash 对不上：%q", got)
	}
	if got := canonical.Hash(freezeIDDomain, []byte(wantIDCanonical)); got[:32] != goldenFreezeID {
		t.Fatalf("手工 canonical 串与期望 freeze_id 对不上：%q", got[:32])
	}

	champion := goldenChampion()
	if err := champion.Validate(); err != nil {
		t.Fatalf("合法冻结节必须通过：%v", err)
	}
	gotSet, err := champion.ComputeSetHash()
	if err != nil {
		t.Fatalf("ComputeSetHash 失败：%v", err)
	}
	if gotSet != goldenSetHash {
		t.Fatalf("set_hash 漂移：got %q want %q", gotSet, goldenSetHash)
	}
	gotID, err := ComputeFreezeID(champion.SetHash, champion.ApprovedBy, champion.ApprovedAt)
	if err != nil {
		t.Fatalf("ComputeFreezeID 失败：%v", err)
	}
	if gotID != goldenFreezeID {
		t.Fatalf("freeze_id 漂移：got %q want %q", gotID, goldenFreezeID)
	}
}

// TestComputeSetHashSortsCopy 钉「review_refs 排副本、不改原切片」。
func TestComputeSetHashSortsCopy(t *testing.T) {
	champion := goldenChampion()
	champion.ReviewRefs = []string{
		"report://analytics/m2/technical#1",
		"report://analytics/m2/investment#1",
	}
	before := champion.ReviewRefs[0]
	got, err := champion.ComputeSetHash()
	if err != nil {
		t.Fatalf("ComputeSetHash 失败：%v", err)
	}
	if got != goldenSetHash {
		t.Fatalf("复核坐标书写顺序不得改变指纹：got %q want %q", got, goldenSetHash)
	}
	if champion.ReviewRefs[0] != before {
		t.Fatalf("编码不得改调用方切片：%q → %q", before, champion.ReviewRefs[0])
	}
}

// TestChampionValidateRejectsBadShape 钉 ReviewRefs 下限、坐标形态与身份字段。
func TestChampionValidateRejectsBadShape(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Champion)
		want   string
	}{
		{"复核少于2", func(c *Champion) { c.ReviewRefs = c.ReviewRefs[:1] }, "至少需要两项"},
		{"复核为空", func(c *Champion) { c.ReviewRefs = nil }, "至少需要两项"},
		{"复核裸坐标", func(c *Champion) { c.ReviewRefs[0] = "analytics/investment.md" }, "://"},
		{"复核未升序", func(c *Champion) {
			c.ReviewRefs = []string{"report://z#1", "report://a#1"}
		}, "去重且升序"},
		{"复核重复", func(c *Champion) {
			c.ReviewRefs = []string{"report://a#1", "report://a#1"}
		}, "去重且升序"},
		{"approved_by_空", func(c *Champion) { c.ApprovedBy = " " }, "approved_by 必填"},
		{"protocol_ref_空", func(c *Champion) { c.ProtocolRef = "" }, "protocol_ref 必填"},
		{"artifact_hash_空", func(c *Champion) { c.ArtifactHash = "" }, "artifact_hash 必填"},
		{"version_hash_大写", func(c *Champion) { c.VersionHash = strings.ToUpper(c.VersionHash) }, "小写 hex"},
		{"evidence_id_定长", func(c *Champion) { c.EvidenceID = strings.Repeat("b", 31) }, "32 位"},
		{"approved_at_偏移", func(c *Champion) { c.ApprovedAt = "2026-12-07T20:00:00+08:00" }, "Z 结尾"},
		{"approved_at_小数秒", func(c *Champion) { c.ApprovedAt = "2026-12-07T12:00:00.001Z" }, "秒级"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			champion := goldenChampion()
			tt.mutate(&champion)
			err := champion.Validate()
			if err == nil {
				t.Fatalf("%s 必须拒绝", tt.name)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("错误必须点名 %q，实际：%v", tt.want, err)
			}
		})
	}
}

// TestChampionValidateRejectsHashMismatch 钉 set_hash / freeze_id 不得自报。
func TestChampionValidateRejectsHashMismatch(t *testing.T) {
	t.Run("set_hash_不匹配", func(t *testing.T) {
		champion := goldenChampion()
		champion.SetHash = strings.Repeat("0", 64)
		err := champion.Validate()
		if err == nil || !strings.Contains(err.Error(), "set_hash") || !strings.Contains(err.Error(), "不一致") {
			t.Fatalf("set_hash 不匹配必须拒绝，实际：%v", err)
		}
	})
	t.Run("freeze_id_不匹配", func(t *testing.T) {
		champion := goldenChampion()
		champion.FreezeID = strings.Repeat("0", 32)
		err := champion.Validate()
		if err == nil || !strings.Contains(err.Error(), "freeze_id") || !strings.Contains(err.Error(), "不一致") {
			t.Fatalf("freeze_id 不匹配必须拒绝，实际：%v", err)
		}
	})
}

// TestComputeFreezeIDRejectsInvalidInput 钉派生函数自身 fail-closed。
func TestComputeFreezeIDRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name       string
		setHash    string
		approvedBy string
		approvedAt string
		want       string
	}{
		{"空set_hash", "", "dave", "2026-12-07T12:00:00Z", "set_hash 必填"},
		{"空approved_by", goldenSetHash, " ", "2026-12-07T12:00:00Z", "approved_by 必填"},
		{"空approved_at", goldenSetHash, "dave", "", "approved_at 必填"},
		{"非法approved_at", goldenSetHash, "dave", "2026-12-07 12:00:00", "RFC3339"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ComputeFreezeID(tt.setHash, tt.approvedBy, tt.approvedAt); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("非法输入必须点名 %q，实际：%v", tt.want, err)
			}
		})
	}
}
