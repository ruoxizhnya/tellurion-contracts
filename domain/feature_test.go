package domain

import (
	"strings"
	"testing"
	"time"
)

// TestFeatureKey 钉住强类型键的三件事：类型由 T 推导、同名不同类型拒绝、
// 按错误类型解析拒绝。
func TestFeatureKey(t *testing.T) {
	key, err := NewFeatureKey[float64](FeatureKeySpec{
		Name: "pe_ttm", Unit: "ratio", Owner: "core/pkg/expression",
		VisibleAtRule: "announcement_day", Version: 1,
	})
	if err != nil {
		t.Fatalf("NewFeatureKey 报错: %v", err)
	}
	if key.DType() != DTypeFloat64 || key.Name() != "pe_ttm" || key.Version() != 1 {
		t.Fatalf("键字段不符: %+v", key)
	}
	if _, err := NewFeatureKey[[]float64](FeatureKeySpec{Name: "bad", Unit: "u", Owner: "o", VisibleAtRule: "r", Version: 1}); err == nil {
		t.Fatal("不支持的值类型必须拒绝")
	}
	if _, err := NewFeatureKey[float64](FeatureKeySpec{Name: "pe_ttm", Unit: "", Owner: "o", VisibleAtRule: "r", Version: 1}); err == nil {
		t.Fatal("缺 unit 必须拒绝（无量纲也要显式写）")
	}
	if _, err := NewFeatureKey[float64](FeatureKeySpec{Name: "pe_ttm", Unit: "ratio", Owner: "o", VisibleAtRule: "r", Version: 0}); err == nil {
		t.Fatal("版本必须为正")
	}

	catalog := NewFeatureCatalog()
	if err := RegisterKey(catalog, key, FeatureLifecycleActive); err != nil {
		t.Fatalf("RegisterKey 报错: %v", err)
	}
	if err := RegisterKey(catalog, key, FeatureLifecycleActive); err != nil {
		t.Fatalf("重复登记同一身份应幂等，得到 %v", err)
	}
	other, err := NewFeatureKey[int64](FeatureKeySpec{
		Name: "pe_ttm", Unit: "ratio", Owner: "core/pkg/expression",
		VisibleAtRule: "announcement_day", Version: 1,
	})
	if err != nil {
		t.Fatalf("构造 int64 键报错: %v", err)
	}
	err = RegisterKey(catalog, other, FeatureLifecycleActive)
	if err == nil || !strings.Contains(err.Error(), "同名不同类型") {
		t.Fatalf("同名不同类型必须拒绝，得到 %v", err)
	}

	if _, err := Resolve[float64](catalog, "pe_ttm"); err != nil {
		t.Fatalf("正确类型的 Resolve 报错: %v", err)
	}
	if _, err := Resolve[int64](catalog, "pe_ttm"); err == nil {
		t.Fatal("错误类型的 Resolve 必须拒绝（不得静默截断）")
	}
	if _, err := Resolve[float64](catalog, "not_registered"); err == nil {
		t.Fatal("未登记特征必须拒绝")
	}

	retired := FeatureCatalogEntry{
		Name: "legacy_factor", DType: DTypeFloat64, Unit: "ratio", Owner: "core",
		VisibleAtRule: "after_close", Version: 2, Lifecycle: FeatureLifecycleRetired,
	}
	if err := catalog.Register(retired); err != nil {
		t.Fatalf("登记退役特征应成功: %v", err)
	}
	if _, err := Resolve[float64](catalog, "legacy_factor"); err == nil {
		t.Fatal("退役特征不可读取")
	}
	revive := retired
	revive.Lifecycle = FeatureLifecycleActive
	if err := catalog.Register(revive); err == nil {
		t.Fatal("退役特征不得原地复活")
	}

	entries := catalog.Entries()
	if len(entries) != 2 || entries[0].Name != "legacy_factor" || entries[1].Name != "pe_ttm" {
		t.Fatalf("Entries 未按名字升序返回: %+v", entries)
	}
	if FeatureLifecycleActive.String() != "active" || !FeatureLifecycleRetired.Valid() ||
		FeatureLifecycle("zombie").Valid() {
		t.Fatal("FeatureLifecycle 词表校验不符")
	}
	if DTypeFloat64.String() != "float64" || !DTypeTime.Valid() || DType("decimal").Valid() {
		t.Fatal("DType 词表校验不符")
	}
	if _, err := DTypeOf[time.Time](); err != nil {
		t.Fatalf("time.Time 应是合法特征类型: %v", err)
	}
	for _, ok := range []DType{""} {
		if ok.Valid() {
			t.Fatal("零值 dtype 不得合法")
		}
	}
	if err := RegisterKey[int64](catalog, FeatureKey[int64]{}, FeatureLifecycleActive); err == nil {
		t.Fatal("零值键不得登记")
	}
	if err := catalog.Register(FeatureCatalogEntry{
		Name: "bad_dtype", DType: "decimal", Unit: "ratio", Owner: "core",
		VisibleAtRule: "after_close", Version: 1, Lifecycle: FeatureLifecycleActive,
	}); err == nil {
		t.Fatal("非法 dtype 必须拒绝登记")
	}
}
