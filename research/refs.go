package research

// refs.go 是研究协议的坐标形状（设计 §2 / §3.4）。引用按**角色**分四类，
// 校验规则不同，不能互相顶替：
//
//   - 对象引用（SpecRef / ProtocolRef）：`{id, version, content_hash}` 三元组，
//     缺一即拒，必须能在 owner 仓读回并比对 hash；
//   - 版本化外部引用（snapshot_ref / return_definition_ref / metric_caliber_ref /
//     cost_model_ref）：非空、带命名空间/版本的字符串，由 owner 校验可解析性，
//     不要求三元组、也不按对象读回；
//   - 可空外部引用（baseline_ref / benchmark_ref）：`null` 有明确语义
//     （无基线 / 无基准），非 null 时按版本化外部引用校验；**空串一律拒**；
//   - 来源引用（members.source_ref）：非空 URI/文本，不参与对象身份校验。
//
// 本包只校验形状；「ref 指向的对象存不存在」「hash 是否等于 owner 仓读回值」
// 需要外部真相，归各 owner 仓的登记/读回端点（ref_not_found / ref_hash_mismatch）。
// 本包不解析「最新版本」，也不拿空串补缺。

// SpecRef 是 ResearchSpec / UniverseSpec / LabelSpec 的版本化对象引用三元组。
type SpecRef struct {
	// ID 是被引用对象的稳定 ID。
	ID string `json:"id"`
	// Version 是被引用对象的版本；M0 只接受 "v1"。
	Version string `json:"version"`
	// ContentHash 是被引用对象派生出的 64 位小写 hex。
	ContentHash string `json:"content_hash"`
}

// Validate 校验三元组形状：三个字段缺一即拒。
func (r SpecRef) Validate() error {
	if err := validateStableID("ref.id", r.ID); err != nil {
		return err
	}
	if err := validateVersion("ref.version", r.Version); err != nil {
		return err
	}
	return validateHex64("ref.content_hash", r.ContentHash)
}

// canonical 是三元组的 canonical 对象（字段按声明顺序）。
func (r SpecRef) canonical() (string, error) {
	id, err := canonString(r.ID)
	if err != nil {
		return "", err
	}
	version, err := canonString(r.Version)
	if err != nil {
		return "", err
	}
	hash, err := canonString(r.ContentHash)
	if err != nil {
		return "", err
	}
	return canonObject([]canonField{
		{"id", id},
		{"version", version},
		{"content_hash", hash},
	}), nil
}

// ProtocolRef 是供 agent / orchestration 读取协议坐标的三元组（设计 §2.5）。
//
// `ContentHash` 指向**被引用协议**的 content_hash。`Hash()` 派生的是这个引用
// 三元组自身的身份（域标签 `tellurion.research.protocol_ref/v1`），用于幂等键 /
// 审计，不写回 ContentHash；它不承载结论、订单或审批。
type ProtocolRef struct {
	// ProtocolID 是协议稳定 ID。
	ProtocolID string `json:"protocol_id"`
	// Version 是协议版本；M0 只接受 "v1"。
	Version string `json:"version"`
	// ContentHash 是被引用协议的 64 位小写 hex。
	ContentHash string `json:"content_hash"`
}

// Validate 校验三元组形状：三个字段缺一即拒。
func (r ProtocolRef) Validate() error {
	if err := validateStableID("protocol_id", r.ProtocolID); err != nil {
		return err
	}
	if err := validateVersion("version", r.Version); err != nil {
		return err
	}
	return validateHex64("content_hash", r.ContentHash)
}

// canonicalBytes 假定 Validate 已通过。
func (r ProtocolRef) canonicalBytes() ([]byte, error) {
	protocolID, err := canonString(r.ProtocolID)
	if err != nil {
		return nil, err
	}
	version, err := canonString(r.Version)
	if err != nil {
		return nil, err
	}
	hash, err := canonString(r.ContentHash)
	if err != nil {
		return nil, err
	}
	return []byte(canonObject([]canonField{
		{"protocol_id", protocolID},
		{"version", version},
		{"content_hash", hash},
	})), nil
}

// CanonicalBytes 返回引用三元组的 canonical UTF-8 JSON 字节。
func (r ProtocolRef) CanonicalBytes() ([]byte, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return r.canonicalBytes()
}

// Hash 派生引用三元组自身的身份 hash（三元组没有自指字段）。
func (r ProtocolRef) Hash() (string, error) {
	if err := r.Validate(); err != nil {
		return "", err
	}
	canonical, err := r.canonicalBytes()
	if err != nil {
		return "", err
	}
	return hashCanonical(DomainProtocolRefHash, canonical), nil
}

// SnapshotRef 是研究协议依赖的数据集坐标（设计 §2.4）。
//
// 它是**版本化外部引用 + 来源**的组合，不是快照 hash：逐窗的实际快照 hash
// 仍由 run provenance / OOS 证据记录，协议不得伪造单一逐窗 hash。
//
// `DataVersion` 为 nil 表示未提供版本（wire 出 `null`）；非 nil 时不能是空串。
type SnapshotRef struct {
	// DatasetIdentity 是数据集身份（非空）。
	DatasetIdentity string `json:"dataset_identity"`
	// DataVersion 是数据集版本（可选；nil = 未提供）。
	DataVersion *string `json:"data_version"`
	// Source 是快照来源说明（非空）。
	Source string `json:"source"`
}

// Validate 校验数据集坐标：身份与来源缺一即拒；DataVersion 非 nil 时不得为空串。
func (r SnapshotRef) Validate() error {
	if err := validateNonBlank("snapshot_ref.dataset_identity", r.DatasetIdentity); err != nil {
		return err
	}
	if err := validateOptionalNonEmptyString("snapshot_ref.data_version", r.DataVersion); err != nil {
		return err
	}
	return validateNonBlank("snapshot_ref.source", r.Source)
}

// canonical 是数据集坐标的 canonical 对象（字段按声明顺序）。
func (r SnapshotRef) canonical() (string, error) {
	identity, err := canonString(r.DatasetIdentity)
	if err != nil {
		return "", err
	}
	dataVersion := "null"
	if r.DataVersion != nil {
		dataVersion, err = canonString(*r.DataVersion)
		if err != nil {
			return "", err
		}
	}
	source, err := canonString(r.Source)
	if err != nil {
		return "", err
	}
	return canonObject([]canonField{
		{"dataset_identity", identity},
		{"data_version", dataVersion},
		{"source", source},
	}), nil
}

// ResearchContext 是写入 agent 每次 experiment 的 `params` 的坐标（设计 §2.5）。
//
// 它只作坐标：不承载结论、不改既有 NumTrials 语义、不建第二证据账。
// `TrialID` 是 32 位小写 hex；`RegistrationMode` / `EvidenceEligibility` 在 M0
// 只能是 retrospective_replay / research_only。
type ResearchContext struct {
	// ProtocolRef 指向本次 experiment 使用的冻结协议。
	ProtocolRef ProtocolRef `json:"protocol_ref"`
	// TrialID 是编排生成的 trial 身份（32 位小写 hex）。
	TrialID string `json:"trial_id"`
	// RegistrationMode 在 M0 只能是 retrospective_replay。
	RegistrationMode RegistrationMode `json:"registration_mode"`
	// EvidenceEligibility 在 M0 只能是 research_only。
	EvidenceEligibility EvidenceEligibility `json:"evidence_eligibility"`
}

// Validate 校验坐标形状与 M0 词表。
func (c ResearchContext) Validate() error {
	if err := c.ProtocolRef.Validate(); err != nil {
		return err
	}
	if err := validateTrialID("trial_id", c.TrialID); err != nil {
		return err
	}
	return validateModeEligibility(c.RegistrationMode, c.EvidenceEligibility)
}
