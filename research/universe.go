package research

import (
	"fmt"
	"sort"
)

// universe.go 是 M0 的票池形状（UniverseSpec，设计 §2.2）。
//
// 它只落「显式成员 + 逐票来源/上市退市窗口」；不做动态筛选、不建第二份 PIT
// 判定。显式 symbols 不得自动置 PIT 合格：`pit_assertion` 在 M0 只能是
// `not_asserted`，bar 读取仍由 data 的 ReadBarsAsOf 执行 PIT 闸门。

// UniverseMember 是票池里的一个显式成员。
//
// `DelistedOn` 用 `*string` 表达三态：nil = 未退市（wire 发 `null`）；
// 非 nil = `YYYY-MM-DD`，且不得早于 `ListedOn`。空串不是「未退市」——
// 未退市请写 null，空串一律拒。
type UniverseMember struct {
	// Symbol 是标的代码（形状由 data owner 定；本包只要求非空）。
	Symbol string `json:"symbol"`
	// InclusionReason 是逐票入选原因。
	InclusionReason string `json:"inclusion_reason"`
	// SourceRef 是逐票来源引用（研究夹具登记，不是 PIT 合格证明）。
	SourceRef string `json:"source_ref"`
	// ListedOn 是上市日（YYYY-MM-DD）。
	ListedOn string `json:"listed_on"`
	// DelistedOn 是退市日（YYYY-MM-DD）；nil = 未退市。
	DelistedOn *string `json:"delisted_on"`
}

// validate 校验单票成员。
func (m UniverseMember) validate(index int) error {
	if err := validateNonBlank("members["+itoa(index)+"].symbol", m.Symbol); err != nil {
		return err
	}
	if err := validateNonBlank("members["+itoa(index)+"].inclusion_reason", m.InclusionReason); err != nil {
		return err
	}
	if err := validateNonBlank("members["+itoa(index)+"].source_ref", m.SourceRef); err != nil {
		return err
	}
	listed, err := parseCanonicalDate("members["+itoa(index)+"].listed_on", m.ListedOn)
	if err != nil {
		return err
	}
	if m.DelistedOn == nil {
		return nil
	}
	if *m.DelistedOn == "" {
		return fmt.Errorf("%w: members[%d].delisted_on 是空串；未退市请写 null", ErrInvalidSpec, index)
	}
	delisted, err := parseCanonicalDate("members["+itoa(index)+"].delisted_on", *m.DelistedOn)
	if err != nil {
		return err
	}
	if delisted.Before(listed) {
		return fmt.Errorf("%w: members[%d].delisted_on(%s) 早于 listed_on(%s)", ErrInvalidSpec, index, *m.DelistedOn, m.ListedOn)
	}
	return nil
}

// UniverseSpec 是票池的版本化身份与显式成员。
//
// `Symbols` 与 `Members` 必须表示同一集合且一一对应；canonical 会把两者都按
// symbol 升序。`Symbols` 会去重校验——重复 symbol 不是「多写了一遍」而是
// 成员身份歧义，直接拒。
type UniverseSpec struct {
	// UniverseID 是票池稳定 ID。
	UniverseID string `json:"universe_id"`
	// Version 是版本号；M0 只接受 "v1"。
	Version string `json:"version"`
	// MembershipRule 在 M0 只能是 explicit_symbols。
	MembershipRule MembershipRule `json:"membership_rule"`
	// EffectiveStart / EffectiveEnd 是票池生效区间（YYYY-MM-DD）。
	EffectiveStart string `json:"effective_start"`
	EffectiveEnd   string `json:"effective_end"`
	// Symbols 是显式成员；必填、至少 1 项、不得重复。
	Symbols []string `json:"symbols"`
	// 六类逐票规则：新增/改语义要升版本。
	ListingAgeRule      string `json:"listing_age_rule"`
	SuspensionRule      string `json:"suspension_rule"`
	STRule              string `json:"st_rule"`
	LiquidityRule       string `json:"liquidity_rule"`
	PriceRule           string `json:"price_rule"`
	DelistingRule       string `json:"delisting_rule"`
	CorporateActionRule string `json:"corporate_action_rule"`
	// Members 是逐票原因/来源/上市退市窗口；必须与 Symbols 一一对应。
	Members []UniverseMember `json:"members"`
	// PITAssertion 在 M0 只能是 not_asserted。
	PITAssertion PITAssertion `json:"pit_assertion"`
	// RegistrationMode / EvidenceEligibility 在 M0 只能是
	// retrospective_replay / research_only。
	RegistrationMode    RegistrationMode    `json:"registration_mode"`
	EvidenceEligibility EvidenceEligibility `json:"evidence_eligibility"`
	// ContentHash 是派生值；缺失/不符一律拒。
	ContentHash string `json:"content_hash"`
}

// validateShape 校验除 content_hash 比对以外的全部形状/取值。
func (u UniverseSpec) validateShape() error {
	if err := validateStableID("universe_id", u.UniverseID); err != nil {
		return err
	}
	if err := validateVersion("version", u.Version); err != nil {
		return err
	}
	if !u.MembershipRule.valid() {
		return fmt.Errorf("%w: membership_rule=%q，M0 只接受 %q", ErrInvalidEnum, u.MembershipRule, MembershipExplicitSymbols)
	}
	if err := validateDateRange("effective_start", u.EffectiveStart, "effective_end", u.EffectiveEnd); err != nil {
		return err
	}
	if err := validateStringList("symbols", u.Symbols, true, true); err != nil {
		return err
	}
	for _, field := range []struct{ name, value string }{
		{"listing_age_rule", u.ListingAgeRule},
		{"suspension_rule", u.SuspensionRule},
		{"st_rule", u.STRule},
		{"liquidity_rule", u.LiquidityRule},
		{"price_rule", u.PriceRule},
		{"delisting_rule", u.DelistingRule},
		{"corporate_action_rule", u.CorporateActionRule},
	} {
		if err := validateNonBlank(field.name, field.value); err != nil {
			return err
		}
	}
	if u.Members == nil {
		return fmt.Errorf("%w: members 必填（未提供与空数组不是一回事；空数组请写 []）", ErrInvalidSpec)
	}
	if len(u.Members) != len(u.Symbols) {
		return fmt.Errorf("%w: members 数量 %d 与 symbols 数量 %d 不一致（必须逐票一一对应）", ErrInvalidSpec, len(u.Members), len(u.Symbols))
	}
	memberSymbols := make([]string, 0, len(u.Members))
	for i, m := range u.Members {
		if err := m.validate(i); err != nil {
			return err
		}
		memberSymbols = append(memberSymbols, m.Symbol)
	}
	sortedSymbols := sortStringsCopy(u.Symbols)
	sortedMembers := sortStringsCopy(memberSymbols)
	for i := range sortedSymbols {
		if sortedSymbols[i] != sortedMembers[i] {
			return fmt.Errorf("%w: members 与 symbols 不是同一集合：symbols[%d]=%q，members 侧=%q", ErrInvalidSpec, i, sortedSymbols[i], sortedMembers[i])
		}
	}
	if !u.PITAssertion.valid() {
		return fmt.Errorf("%w: pit_assertion=%q，M0 只接受 %q", ErrInvalidEnum, u.PITAssertion, PITNotAsserted)
	}
	return validateModeEligibility(u.RegistrationMode, u.EvidenceEligibility)
}

// canonicalMember 是单票成员的 canonical 对象（按结构体字段序）。
func canonicalMember(m UniverseMember) (string, error) {
	symbol, err := canonString(m.Symbol)
	if err != nil {
		return "", err
	}
	reason, err := canonString(m.InclusionReason)
	if err != nil {
		return "", err
	}
	source, err := canonString(m.SourceRef)
	if err != nil {
		return "", err
	}
	listed, err := canonString(m.ListedOn)
	if err != nil {
		return "", err
	}
	delisted := "null"
	if m.DelistedOn != nil {
		delisted, err = canonString(*m.DelistedOn)
		if err != nil {
			return "", err
		}
	}
	return canonObject([]canonField{
		{"symbol", symbol},
		{"inclusion_reason", reason},
		{"source_ref", source},
		{"listed_on", listed},
		{"delisted_on", delisted},
	}), nil
}

// sortMembersBySymbol 按 symbol 升序排成员；调用方传副本。
func sortMembersBySymbol(members []UniverseMember) {
	sort.SliceStable(members, func(i, j int) bool { return members[i].Symbol < members[j].Symbol })
}

// canonicalBytes 假定 validateShape 已通过；members 按 symbol 升序。
func (u UniverseSpec) canonicalBytes() ([]byte, error) {
	symbols, err := canonStrings(sortStringsCopy(u.Symbols))
	if err != nil {
		return nil, err
	}
	sortedMembers := append([]UniverseMember(nil), u.Members...)
	sortMembersBySymbol(sortedMembers)
	encodedMembers := make([]string, 0, len(sortedMembers))
	for _, m := range sortedMembers {
		obj, err := canonicalMember(m)
		if err != nil {
			return nil, err
		}
		encodedMembers = append(encodedMembers, obj)
	}
	universeID, err := canonString(u.UniverseID)
	if err != nil {
		return nil, err
	}
	version, err := canonString(u.Version)
	if err != nil {
		return nil, err
	}
	rule, err := canonString(string(u.MembershipRule))
	if err != nil {
		return nil, err
	}
	start, err := canonString(u.EffectiveStart)
	if err != nil {
		return nil, err
	}
	end, err := canonString(u.EffectiveEnd)
	if err != nil {
		return nil, err
	}
	fields := make([]canonField, 0, 18)
	fields = append(fields,
		canonField{"universe_id", universeID},
		canonField{"version", version},
		canonField{"membership_rule", rule},
		canonField{"effective_start", start},
		canonField{"effective_end", end},
		canonField{"symbols", symbols},
	)
	// 六个规则字段按声明顺序编码。
	for _, pair := range []struct{ key, value string }{
		{"listing_age_rule", u.ListingAgeRule},
		{"suspension_rule", u.SuspensionRule},
		{"st_rule", u.STRule},
		{"liquidity_rule", u.LiquidityRule},
		{"price_rule", u.PriceRule},
		{"delisting_rule", u.DelistingRule},
		{"corporate_action_rule", u.CorporateActionRule},
	} {
		enc, err := canonString(pair.value)
		if err != nil {
			return nil, err
		}
		fields = append(fields, canonField{pair.key, enc})
	}
	fields = append(fields, canonField{"members", canonObjectArray(encodedMembers)})
	pit, err := canonString(string(u.PITAssertion))
	if err != nil {
		return nil, err
	}
	mode, err := canonString(string(u.RegistrationMode))
	if err != nil {
		return nil, err
	}
	eligibility, err := canonString(string(u.EvidenceEligibility))
	if err != nil {
		return nil, err
	}
	fields = append(fields,
		canonField{"pit_assertion", pit},
		canonField{"registration_mode", mode},
		canonField{"evidence_eligibility", eligibility},
	)
	return []byte(canonObject(fields)), nil
}

// deriveHash 由 canonical 内容派生 content_hash（不读 u.ContentHash）。
func (u UniverseSpec) deriveHash() (string, error) {
	canonical, err := u.canonicalBytes()
	if err != nil {
		return "", err
	}
	return hashCanonical(DomainUniverseSpecHash, canonical), nil
}

// CanonicalBytes 返回 canonical UTF-8 JSON 字节（不含 content_hash）。
func (u UniverseSpec) CanonicalBytes() ([]byte, error) {
	if err := u.validateShape(); err != nil {
		return nil, err
	}
	return u.canonicalBytes()
}

// Hash 派生 content_hash（64 位小写 hex），不读 u.ContentHash。
func (u UniverseSpec) Hash() (string, error) {
	if err := u.validateShape(); err != nil {
		return "", err
	}
	return u.deriveHash()
}

// Validate 校验形状并核对声称的 content_hash。
func (u UniverseSpec) Validate() error {
	if err := u.validateShape(); err != nil {
		return err
	}
	if err := validateHex64("content_hash", u.ContentHash); err != nil {
		return err
	}
	derived, err := u.deriveHash()
	if err != nil {
		return err
	}
	if u.ContentHash != derived {
		return fmtHashMismatch("UniverseSpec", u.ContentHash, derived)
	}
	return nil
}
