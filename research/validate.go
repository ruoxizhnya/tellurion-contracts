package research

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// validate.go 是四类研究形状共用的纯校验原语（零 I/O，ADR-0004）。
//
// 这里只回答「形状/取值是否自洽」；「ref 指向的对象在不在 owner 仓」
// 需要外部真相，归各 owner 仓的登记端点（设计 §3.4）。

var (
	// stableIDPattern 是 research_id / universe_id / label_id / protocol_id 的冻结形状。
	// 长度 3~64，首字符必须是 [a-z0-9]；后接 [a-z0-9._-]。
	stableIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{2,63}$`)
	// versionedRefPattern 是「版本化外部引用」的形状（设计 §2 / §3.4）：
	// 非空、带命名空间/版本。接受两种冻结写法：
	//   - `core.walkforward.metrics/v1`（路径式）；
	//   - `ashare-metric-v1`（core 现有指标口径 ID）。
	// 裸字符串（无 `/vN` 也无 `-vN`）一律拒绝：无版本引用无法固定口径。
	versionedRefPattern = regexp.MustCompile(`^(?:[a-z0-9][a-z0-9._:-]*/v[0-9]+|[a-z0-9][a-z0-9._:-]*-v[0-9]+)$`)
	// utcSecondStamp 是冻结的 RFC3339 UTC 秒级时间戳形状（设计 §3.2.6）。
	utcSecondStamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`)
)

// validateVersion 只接受 VersionV1。
func validateVersion(field, version string) error {
	if strings.TrimSpace(version) == "" {
		return fmt.Errorf("%w: %s 缺失", ErrInvalidVersion, field)
	}
	if version != VersionV1 {
		return fmt.Errorf("%w: %s=%q，M0 只接受 %q", ErrInvalidVersion, field, version, VersionV1)
	}
	return nil
}

// validateStableID 校验稳定 ID 形状。
func validateStableID(field, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: %s 缺失", ErrInvalidSpec, field)
	}
	if !stableIDPattern.MatchString(id) {
		return fmt.Errorf("%w: %s=%q 不符合稳定 ID 形状 ^[a-z0-9][a-z0-9._-]{2,63}$", ErrInvalidSpec, field, id)
	}
	return nil
}

// validateNonBlank 校验必填文本字段（允许内部空白，拒绝空白串）。
func validateNonBlank(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s 必填且不能是空白", ErrInvalidSpec, field)
	}
	return nil
}

// validateStringList 校验字符串数组：
//   - requirePresent=true 时 nil 与空数组都拒（必填且至少一项）；
//   - requirePresent=false 时 nil 拒、空数组合法（字段必须在，但内容可为空）；
//   - 每一项不能是空白；sortedValues=true 时重复项拒。
func validateStringList(field string, values []string, requirePresent, rejectDuplicates bool) error {
	if values == nil {
		return fmt.Errorf("%w: %s 必填（未提供与空数组不是一回事；空数组请写 []）", ErrInvalidSpec, field)
	}
	if requirePresent && len(values) == 0 {
		return fmt.Errorf("%w: %s 至少需要一项", ErrInvalidSpec, field)
	}
	seen := make(map[string]bool, len(values))
	for i, v := range values {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("%w: %s[%d] 是空白", ErrInvalidSpec, field, i)
		}
		if rejectDuplicates {
			if seen[v] {
				return fmt.Errorf("%w: %s 重复出现 %q", ErrInvalidSpec, field, v)
			}
			seen[v] = true
		}
	}
	return nil
}

// validateMetrics 校验指标数组：每项必须在冻结词表内、不能重复。
// requirePresent=false 时允许空数组，但 nil 仍拒（字段必须提供）。
func validateMetrics(field string, values []string, requirePresent bool) error {
	if err := validateStringList(field, values, requirePresent, true); err != nil {
		return err
	}
	for i, v := range values {
		if !validMetric(v) {
			return fmt.Errorf("%w: %s[%d]=%q 不在冻结指标词表（avg_test_sharpe / avg_test_return / avg_degradation / overall_pass）",
				ErrInvalidEnum, field, i, v)
		}
	}
	return nil
}

// validateFiniteNonNegative 校验有限非负十进制数字（≤6 位小数）。
func validateFiniteNonNegative(field string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%w: %s 必须是有限数，得到 %v", ErrInvalidSpec, field, v)
	}
	if v < 0 {
		return fmt.Errorf("%w: %s 不能为负，得到 %v", ErrInvalidSpec, field, v)
	}
	if _, err := canonicalNumber(v); err != nil {
		return fmt.Errorf("%s：%w", field, err)
	}
	return nil
}

// validateFinitePositive 校验有限正十进制数字（≤6 位小数）。
func validateFinitePositive(field string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%w: %s 必须是有限数，得到 %v", ErrInvalidSpec, field, v)
	}
	if v <= 0 {
		return fmt.Errorf("%w: %s 必须 > 0，得到 %v", ErrInvalidSpec, field, v)
	}
	if _, err := canonicalNumber(v); err != nil {
		return fmt.Errorf("%s：%w", field, err)
	}
	return nil
}

// validatePositiveInt 校验正整数。
func validatePositiveInt(field string, v int) error {
	if v <= 0 {
		return fmt.Errorf("%w: %s 必须是正整数，得到 %d", ErrInvalidSpec, field, v)
	}
	return nil
}

// parseCanonicalDate 解析并校验零填充的 YYYY-MM-DD。
func parseCanonicalDate(field, value string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", value)
	if err != nil || t.Format("2006-01-02") != value {
		return time.Time{}, fmt.Errorf("%w: %s=%q 不是 YYYY-MM-DD 日期", ErrInvalidSpec, field, value)
	}
	return t, nil
}

// validateDateRange 校验两端都是 YYYY-MM-DD 且结束不早于开始。
func validateDateRange(startField, start, endField, end string) error {
	s, err := parseCanonicalDate(startField, start)
	if err != nil {
		return err
	}
	e, err := parseCanonicalDate(endField, end)
	if err != nil {
		return err
	}
	if e.Before(s) {
		return fmt.Errorf("%w: %s(%s) 早于 %s(%s)", ErrInvalidSpec, endField, end, startField, start)
	}
	return nil
}

// parseRFC3339UTC 解析冻结的 RFC3339 UTC 秒级时间戳（`YYYY-MM-DDTHH:MM:SSZ`）。
//
// 设计 §3.2.6：时间戳只允许秒级精度、`Z` 结尾，不带小数秒、不带本地时区。
// 解析结果按原文本再格式化一次，确保不是「看起来像」的畸形输入。
func parseRFC3339UTC(field, value string) (time.Time, error) {
	if !utcSecondStamp.MatchString(value) {
		return time.Time{}, fmt.Errorf("%w: %s=%q 不是 RFC3339 UTC 秒级时间戳（要求 YYYY-MM-DDTHH:MM:SSZ）", ErrInvalidSpec, field, value)
	}
	t, err := time.Parse("2006-01-02T15:04:05Z", value)
	if err != nil || t.Format("2006-01-02T15:04:05Z") != value {
		return time.Time{}, fmt.Errorf("%w: %s=%q 不是合法时间戳", ErrInvalidSpec, field, value)
	}
	return t.UTC(), nil
}

// validateHex64 校验 64 位小写 hex（content hash）。
func validateHex64(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s 缺失", ErrHashMissing, field)
	}
	if !isLowerHex(value, 64) {
		return fmt.Errorf("%w: %s=%q 不是 64 位小写 hex", ErrHashMissing, field, value)
	}
	return nil
}

// validateTrialID 校验 trial_id：32 位小写 hex（设计 §5.1）。
func validateTrialID(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s 缺失", ErrInvalidSpec, field)
	}
	if !isLowerHex(value, 32) {
		return fmt.Errorf("%w: %s=%q 不是 32 位小写 hex", ErrInvalidSpec, field, value)
	}
	return nil
}

// isLowerHex 报告 s 是否恰好 n 位 [0-9a-f]。
func isLowerHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// validateModeEligibility 校验 M0 只允许 retrospective_replay + research_only。
func validateModeEligibility(mode RegistrationMode, eligibility EvidenceEligibility) error {
	if !mode.valid() {
		return fmt.Errorf("%w: registration_mode=%q，M0 只接受 %q", ErrInvalidEnum, mode, RegistrationRetrospectiveReplay)
	}
	if !eligibility.valid() {
		return fmt.Errorf("%w: evidence_eligibility=%q，M0 只接受 %q", ErrInvalidEnum, eligibility, EvidenceResearchOnly)
	}
	return nil
}

// validateVersionedRef 校验版本化引用字符串。
func validateVersionedRef(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: %s 必填", ErrInvalidSpec, field)
	}
	if !versionedRefPattern.MatchString(value) {
		return fmt.Errorf("%w: %s=%q 不是版本化引用（期望形如 core.walkforward.metrics/v1）", ErrInvalidSpec, field, value)
	}
	return nil
}

// validateOptionalVersionedRef 校验可空版本化引用：nil = 未提供；非 nil 不得是空串。
func validateOptionalVersionedRef(field string, value *string) error {
	if value == nil {
		return nil
	}
	return validateVersionedRef(field, *value)
}

// validateStringMap 校验字符串映射：必须提供（nil 拒），键/值不能是空白。
func validateStringMap(field string, m map[string]string) error {
	if m == nil {
		return fmt.Errorf("%w: %s 必填（未提供与空对象不是一回事；空对象请写 {}）", ErrInvalidSpec, field)
	}
	for k, v := range m {
		if strings.TrimSpace(k) == "" {
			return fmt.Errorf("%w: %s 含空白键", ErrInvalidSpec, field)
		}
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("%w: %s[%q] 是空白", ErrInvalidSpec, field, k)
		}
	}
	return nil
}

// itoa 是 strconv.Itoa 的短名，避免在错误路径里反复 import。
func itoa(v int) string { return strconv.Itoa(v) }

// fmtHashMismatch 统一 hash 不符的错误文本（保留 errors.Is 到 ErrHashMismatch）。
func fmtHashMismatch(kind, claimed, derived string) error {
	return fmt.Errorf("%w: %s 声称 %q，重算 %q", ErrHashMismatch, kind, claimed, derived)
}

// validateOptionalNonEmptyString 校验可空字符串：nil = 未提供；非 nil 不得是空串。
//
// 设计 §3.2 固定「可空字段统一写 null」：空串不是「没有」，会把
// 「无基准」与「基准填漏了」混成同一个值。
func validateOptionalNonEmptyString(field string, value *string) error {
	if value == nil {
		return nil
	}
	if strings.TrimSpace(*value) == "" {
		return fmt.Errorf("%w: %s 非 nil 时不能是空白；未提供请写 null", ErrInvalidSpec, field)
	}
	return nil
}

// invalidEnumError 让枚举错误的文本统一，同时保留 errors.Is(err, ErrInvalidEnum)。
type invalidEnumError struct {
	field   string
	got     string
	allowed string
}

func (e *invalidEnumError) Error() string {
	return fmt.Sprintf("%s=%q 不在冻结词表（允许：%s）", e.field, e.got, e.allowed)
}

// Unwrap 把枚举错误归到 ErrInvalidEnum。
func (e *invalidEnumError) Unwrap() error { return ErrInvalidEnum }
