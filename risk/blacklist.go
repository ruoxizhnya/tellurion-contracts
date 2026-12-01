package risk

// blacklist.go —— 治理黑名单（V-31 / ADR-046 D4）**名单内容**的形状与规范化编码。
//
// 为什么这份编码住在契约仓：`list_version_hash` 有两个产出者与两个校验者 ——
// risk 服务（名单真相与审批面，`tellurion-risk:internal/rule/blacklist*.go`）与
// core（按 hash 内容寻址解析名单，`tellurion:pkg/risk/blacklist.go`）。两边各写一份
// 编码时，只要有一处「时间写成 `+08:00` 而非 UTC」「按入库序而非 symbol 序拼串」
// 「多带一个空格」，哈希就会静默对不上；而**两边各自的用例都会绿** —— 这类分歧
// 只有在真去解析某一份名单时才会以「名单哈希不符」的面目出现，且看上去像是数据坏了。
//
// 边界（CT-03 / ADR-040）：本文件只有**形状 + 编码**。名单的录入、申诉、审批、
// 存储与「按公告时间生效」（PIT）判定都不在这里 —— 它们分别归 risk 服务与 core
// 的 `pkg/risk`。本包零 I/O、零时钟、零环境依赖（ADR-0004）。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DomainBlacklistListHash 是名单内容 hash 的域标签，**逐字节冻结**。
//
// 与 `DomainSnapshotHash` 同型：它是内容寻址的域分隔前缀。改它 = 已登记的
// `list_version_hash` 全部作废（core 的名单解析会一律「哈希不符」→ fail-closed 拒单）。
// 要改必须走 ADR 级裁决并升到 v2。
const DomainBlacklistListHash = "tellurion.risk_blacklist_list.v1"

// 名单条目状态（冻结词表，与 `tellurion-risk:internal/rule` 与 core `pkg/risk` 同词）。
//
// 只有这两个取值参与 `Hash()`：`active` 仍可能拦截，`removed` 是复核/申诉后的显式
// 移除态（不再拦截）。未知状态一律 fail-closed —— 认不出 ≠ 不在名单。
const (
	// BlacklistStatusActive 生效中：仍可能拦截（是否真拦截还要过公告时间与有效期）。
	BlacklistStatusActive = "active"
	// BlacklistStatusRemoved 已移除：复核/申诉后的显式状态，不再拦截。
	BlacklistStatusRemoved = "removed"
)

// BlacklistEntry 是名单条目（wire 与 risk 仓 `rule.BlacklistEntry` 逐字段同形）。
//
// **字段顺序即字节顺序**：`Hash()` 用本结构体固定字段序做 JSON 编码，位置化字面量
// 与字段重排都会改变已登记的 `list_version_hash`。加字段同理（要先升域标签语义）。
type BlacklistEntry struct {
	Symbol        string    `json:"symbol"`
	Reason        string    `json:"reason"`
	Source        string    `json:"source"`
	AnnounceTime  time.Time `json:"announce_time"`
	EffectiveFrom time.Time `json:"effective_from"`
	ExpiresAt     time.Time `json:"expires_at"`
	Severity      string    `json:"severity,omitempty"`
	Reviewer      string    `json:"reviewer,omitempty"`
	Status        string    `json:"status"`
}

// BlacklistList 是一份按 `list_version_hash` 内容寻址的名单内容。
//
// `ListID` **不参与** `Hash()`：hash 覆盖的是条目内容本身（内容寻址的对象是
// 「这批条目」），`list_id` 是容器标签，由快照 params 单独钉住并由消费方比对。
// 换句话说：同内容的两个 list_id 派生同一 hash —— 这是有意的，改 list_id 不改内容
// 不该让已登记的 hash 失效。
type BlacklistList struct {
	ListID  string           `json:"list_id"`
	Entries []BlacklistEntry `json:"entries"`
}

// Hash 由名单内容派生 `list_version_hash`（64 位小写 hex）。
//
// **编码口径（生产者与消费者必须逐字节一致）**：
//
//  1. 条目按 `symbol` **升序**排序 —— 书写/入库顺序不同，内容相同必得同一 hash；
//  2. 每条的 JSON 用**本结构体的固定字段序**编码（`json.Marshal(BlacklistEntry)`），
//     可选字段走 `omitempty`；
//  3. 三个时间字段一律先 `.UTC()` —— 同一时刻的 `2026-12-01T08:00:00+08:00` 与
//     `2026-12-01T00:00:00Z` 必须同 hash（`time.Time` 的 `MarshalJSON` 保留偏移量，
//     不折 UTC 就会因时区表示不同而分叉）；
//  4. 帧格式 `len(key):key=len(value):value\n`，首帧是域标签裸写一行 + `\n`，
//     随后 `entry_count` 帧、逐条 `entry` 帧。长度前缀保证条目内容里的分隔符
//     不会造成拼接歧义（与 `Snapshot.Hash` 同构）。
//
// 畸形内容（缺 symbol/reason/source、缺公告时间或有效期、有效期倒序、未知状态、
// 重复 symbol）一律返回错误：**畸形名单不能被当成「没有名单」放过去**（ADR-046 D4）。
func (l BlacklistList) Hash() (string, error) {
	entries := make([]BlacklistEntry, len(l.Entries))
	copy(entries, l.Entries)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Symbol < entries[j].Symbol })

	var b strings.Builder
	b.WriteString(DomainBlacklistListHash)
	b.WriteByte('\n')
	writeField(&b, "entry_count", strconv.Itoa(len(entries)))
	for i, e := range entries {
		if e.Symbol == "" {
			return "", fmt.Errorf("%w: blacklist list %q: entry #%d has no symbol", ErrInvalidParams, l.ListID, i)
		}
		if strings.TrimSpace(e.Reason) == "" {
			return "", fmt.Errorf("%w: blacklist list %q: entry %s has no reason", ErrInvalidParams, l.ListID, e.Symbol)
		}
		if strings.TrimSpace(e.Source) == "" {
			return "", fmt.Errorf("%w: blacklist list %q: entry %s has no source", ErrInvalidParams, l.ListID, e.Symbol)
		}
		if e.AnnounceTime.IsZero() {
			return "", fmt.Errorf("%w: blacklist list %q: entry %s has no announce_time（无公告时间无法做 PIT 判定）",
				ErrInvalidParams, l.ListID, e.Symbol)
		}
		if e.EffectiveFrom.IsZero() || e.ExpiresAt.IsZero() {
			return "", fmt.Errorf("%w: blacklist list %q: entry %s has no validity window", ErrInvalidParams, l.ListID, e.Symbol)
		}
		if !e.ExpiresAt.After(e.EffectiveFrom) {
			return "", fmt.Errorf("%w: blacklist list %q: entry %s expires_at must be after effective_from",
				ErrInvalidParams, l.ListID, e.Symbol)
		}
		if e.Status != BlacklistStatusActive && e.Status != BlacklistStatusRemoved {
			return "", fmt.Errorf("%w: blacklist list %q: entry %s status %q is not active/removed",
				ErrInvalidParams, l.ListID, e.Symbol, e.Status)
		}
		if i > 0 && entries[i-1].Symbol == e.Symbol {
			return "", fmt.Errorf("%w: blacklist list %q: duplicate symbol %s", ErrInvalidParams, l.ListID, e.Symbol)
		}
		canonical := e
		canonical.AnnounceTime = e.AnnounceTime.UTC()
		canonical.EffectiveFrom = e.EffectiveFrom.UTC()
		canonical.ExpiresAt = e.ExpiresAt.UTC()
		raw, err := json.Marshal(canonical)
		if err != nil {
			return "", fmt.Errorf("%w: blacklist list %q: entry %s cannot be canonicalised: %v",
				ErrInvalidParams, l.ListID, e.Symbol, err)
		}
		writeField(&b, "entry", string(raw))
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:]), nil
}
