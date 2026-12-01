package risk

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

// goldenList 是黄金向量的输入，刻意覆盖三件事：
//   - 条目**乱序**（600519 在 000001 前）：考「按 symbol 升序」；
//   - 首条时间用 `+08:00` 表示：考「时间折 UTC」；
//   - 第二条带 `severity` / `reviewer` 且状态是 `removed`：考可选字段与状态词表。
func goldenList() BlacklistList {
	cst := time.FixedZone("CST", 8*3600)
	return BlacklistList{
		ListID: "gl-golden",
		Entries: []BlacklistEntry{
			{
				Symbol:        "600519.SH",
				Reason:        "立案调查",
				Source:        "announcement",
				AnnounceTime:  time.Date(2026, 11, 20, 9, 30, 0, 0, cst),
				EffectiveFrom: time.Date(2026, 11, 21, 0, 0, 0, 0, cst),
				ExpiresAt:     time.Date(2027, 11, 21, 0, 0, 0, 0, cst),
				Status:        BlacklistStatusActive,
			},
			{
				Symbol:        "000001.SZ",
				Reason:        "审计保留意见",
				Source:        "announcement",
				AnnounceTime:  time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC),
				EffectiveFrom: time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC),
				ExpiresAt:     time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
				Severity:      "high",
				Reviewer:      "risk-desk",
				Status:        BlacklistStatusRemoved,
			},
		},
	}
}

// 黄金向量：2026-12-01 在**仓外临时模块**（`replace tellurion => ../tellurion`）里
// 直接调 core 的 `pkg/risk.BlacklistList.Hash()` 取得，退出码 0 —— 不是按本仓实现反推。
// 它钉的是「契约搬家后与 core 现网编码逐字节同 hash」。
const wantGoldenBlacklistHash = "c25143abfda269889475e1ee0bf361190c860305ed96fc18c8eb6753513476a2"

func TestBlacklistListHash_GoldenVector(t *testing.T) {
	got, err := goldenList().Hash()
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if got != wantGoldenBlacklistHash {
		t.Fatalf("Hash() = %s，期望 %s（与 core `pkg/risk.BlacklistList.Hash()` 同 hex；"+
			"向量变 = 编码漂移，会让已登记的 list_version_hash 全部对不上）", got, wantGoldenBlacklistHash)
	}
}

// TestBlacklistListHash_OrderInsensitive 条目书写顺序不同必须同 hash。
func TestBlacklistListHash_OrderInsensitive(t *testing.T) {
	list := goldenList()
	reversed := BlacklistList{ListID: list.ListID, Entries: []BlacklistEntry{list.Entries[1], list.Entries[0]}}

	a, err := list.Hash()
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	b, err := reversed.Hash()
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if a != b {
		t.Fatalf("条目顺序影响 hash：%s / %s —— 排序必须在编码内完成", a, b)
	}
}

// TestBlacklistListHash_TimezoneInsensitive 同一时刻的不同时区表示必须同 hash。
//
// 这是最容易静默分叉的一处：`time.Time.MarshalJSON` 会**保留原偏移量**，
// 不先折 UTC 就会把 `2026-11-20T09:30:00+08:00` 与 `2026-11-20T01:30:00Z`
// 编成两串不同字节。
func TestBlacklistListHash_TimezoneInsensitive(t *testing.T) {
	cstList := goldenList()
	utcList := goldenList()
	for i := range utcList.Entries {
		utcList.Entries[i].AnnounceTime = utcList.Entries[i].AnnounceTime.UTC()
		utcList.Entries[i].EffectiveFrom = utcList.Entries[i].EffectiveFrom.UTC()
		utcList.Entries[i].ExpiresAt = utcList.Entries[i].ExpiresAt.UTC()
	}

	a, err := cstList.Hash()
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	b, err := utcList.Hash()
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if a != b {
		t.Fatalf("时区表示影响 hash：%s / %s —— 时间必须先折 UTC", a, b)
	}
}

// TestBlacklistListHash_FieldOrderInSourceInsensitive 同一份内容的不同书写（JSON 键顺序、
// 时区、条目顺序）经解码后必须归一到同一 hash。
func TestBlacklistListHash_FieldOrderInSourceInsensitive(t *testing.T) {
	// 键顺序刻意打乱，时间用 +08:00，条目顺序也是反的。
	const source = `{
	  "list_id": "gl-golden",
	  "entries": [
	    {"status":"removed","source":"announcement","symbol":"000001.SZ","reason":"审计保留意见",
	     "announce_time":"2026-11-18T00:00:00Z","effective_from":"2026-11-19T00:00:00Z",
	     "expires_at":"2026-12-31T00:00:00Z","reviewer":"risk-desk","severity":"high"},
	    {"reason":"立案调查","status":"active","symbol":"600519.SH","source":"announcement",
	     "announce_time":"2026-11-20T09:30:00+08:00","effective_from":"2026-11-21T00:00:00+08:00",
	     "expires_at":"2027-11-21T00:00:00+08:00"}
	  ]
	}`
	var list BlacklistList
	if err := json.Unmarshal([]byte(source), &list); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	got, err := list.Hash()
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if got != wantGoldenBlacklistHash {
		t.Fatalf("键序/时区/条目序不同的同一份内容 hash = %s，期望 %s", got, wantGoldenBlacklistHash)
	}
}

// TestBlacklistListHash_ContentSensitive 改一位内容必须变 hash（含可选字段）。
func TestBlacklistListHash_ContentSensitive(t *testing.T) {
	base, err := goldenList().Hash()
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	mutations := map[string]func(*BlacklistList){
		"reason 改一个字":   func(l *BlacklistList) { l.Entries[0].Reason = "立案调查2" },
		"source 改一个字":   func(l *BlacklistList) { l.Entries[0].Source = "announcements" },
		"通知时间挪一秒":       func(l *BlacklistList) { l.Entries[0].AnnounceTime = l.Entries[0].AnnounceTime.Add(time.Second) },
		"有效期挪一天":        func(l *BlacklistList) { l.Entries[0].ExpiresAt = l.Entries[0].ExpiresAt.AddDate(0, 0, 1) },
		"severity 去掉":   func(l *BlacklistList) { l.Entries[1].Severity = "" },
		"reviewer 改为空串": func(l *BlacklistList) { l.Entries[1].Reviewer = "" },
		"状态改 removed":    func(l *BlacklistList) { l.Entries[0].Status = BlacklistStatusRemoved },
		"减一条":            func(l *BlacklistList) { l.Entries = l.Entries[:1] },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			list := goldenList()
			mutate(&list)
			got, err := list.Hash()
			if err != nil {
				t.Fatalf("Hash() error = %v", err)
			}
			if got == base {
				t.Fatalf("内容变了 hash 没变（%s）：%s", name, got)
			}
		})
	}
}

// TestBlacklistListHash_ListIDNotCovered list_id 是容器标签，不进内容 hash。
//
// 这是有意的：内容寻址的对象是「这批条目」，list_id 由快照 params 单独钉住并由
// 消费方比对（不符即拒）。改 list_id 不该让已登记的 hash 失效。
func TestBlacklistListHash_ListIDNotCovered(t *testing.T) {
	list := goldenList()
	renamed := goldenList()
	renamed.ListID = "gl-other"

	a, err := list.Hash()
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	b, err := renamed.Hash()
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if a != b {
		t.Fatalf("list_id 混进了内容 hash：%s / %s", a, b)
	}
}

// TestBlacklistListHash_Rejections 畸形名单必须 fail-closed（不能被当成「没有名单」）。
func TestBlacklistListHash_Rejections(t *testing.T) {
	valid := goldenList().Entries[0]
	cases := []struct {
		name    string
		mutate  func(*BlacklistList)
		entries []BlacklistEntry
		want    string
	}{
		{name: "缺 symbol", mutate: func(l *BlacklistList) { l.Entries[0].Symbol = "" }, want: "has no symbol"},
		{name: "reason 只有空白", mutate: func(l *BlacklistList) { l.Entries[0].Reason = "  " }, want: "has no reason"},
		{name: "缺 source", mutate: func(l *BlacklistList) { l.Entries[0].Source = "" }, want: "has no source"},
		{name: "缺公告时间", mutate: func(l *BlacklistList) { l.Entries[0].AnnounceTime = time.Time{} }, want: "announce_time"},
		{name: "缺有效期", mutate: func(l *BlacklistList) { l.Entries[0].ExpiresAt = time.Time{} }, want: "validity window"},
		{
			name:   "有效期倒序",
			mutate: func(l *BlacklistList) { l.Entries[0].ExpiresAt = l.Entries[0].EffectiveFrom },
			want:   "expires_at must be after effective_from",
		},
		{name: "未知状态", mutate: func(l *BlacklistList) { l.Entries[0].Status = "pending" }, want: `status "pending"`},
		{name: "缺状态", mutate: func(l *BlacklistList) { l.Entries[0].Status = "" }, want: "is not active/removed"},
		{
			name:    "重复 symbol",
			entries: []BlacklistEntry{valid, valid},
			want:    "duplicate symbol",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			list := goldenList()
			if tc.mutate != nil {
				tc.mutate(&list)
			}
			if tc.entries != nil {
				list.Entries = tc.entries
			}
			_, err := list.Hash()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("期望错误含 %q，得到 %v", tc.want, err)
			}
			if err != nil && !errors.Is(err, ErrInvalidParams) {
				t.Fatalf("错误必须可 errors.Is(ErrInvalidParams)，得到 %v", err)
			}
		})
	}
}

// TestBlacklistFrozenLiterals 取值与域标签即契约：改任何一个都是跨仓 breaking。
func TestBlacklistFrozenLiterals(t *testing.T) {
	if DomainBlacklistListHash != "tellurion.risk_blacklist_list.v1" {
		t.Fatalf("DomainBlacklistListHash = %q", DomainBlacklistListHash)
	}
	if BlacklistStatusActive != "active" || BlacklistStatusRemoved != "removed" {
		t.Fatalf("状态词表漂移：%q / %q", BlacklistStatusActive, BlacklistStatusRemoved)
	}
}

// TestBlacklistListHash_UniqueAcrossContents 空名单也必须有稳定 hash（不是空串）：
// 「空名单」是合法内容，得能和「算不出来」区分开。
func TestBlacklistListHash_EmptyList(t *testing.T) {
	empty := BlacklistList{ListID: "gl-empty"}
	got, err := empty.Hash()
	if err != nil {
		t.Fatalf("空名单应可哈希（它是合法内容）：%v", err)
	}
	if len(got) != 64 {
		t.Fatalf("hash 长度 = %d，期望 64", len(got))
	}
	// 与「有一条 removed 条目」的名单必须不同。
	if other, err := goldenList().Hash(); err == nil && other == got {
		t.Fatal("空名单与非空名单同 hash")
	}
	// 空名单的期望值同样来自编码口径：独立重建字节流后比对（见下方重建腿）。
	rebuild := sha256.Sum256([]byte(DomainBlacklistListHash + "\n" + "11:entry_count=1:0\n"))
	if hex.EncodeToString(rebuild[:]) != got {
		t.Fatalf("空名单 hash = %s，独立重建 = %s", got, hex.EncodeToString(rebuild[:]))
	}
}
