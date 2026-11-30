package domain

import "testing"

// TestContractVersioning 钉住核心/动态两层的兼容规则：
// 核心主版本变更 ⇒ 拒绝；次版本不足 ⇒ 拒绝；动态主版本变更 ⇒ 兼容但标记 Breaking。
func TestContractVersioning(t *testing.T) {
	v, err := ParseContractVersion("1.2")
	if err != nil || v.Major != 1 || v.Minor != 2 {
		t.Fatalf("ParseContractVersion(1.2) = %+v, %v", v, err)
	}
	if _, err := ParseContractVersion("1.2.3"); err == nil {
		t.Fatal("三段版本号必须拒绝")
	}
	if _, err := ParseContractVersion(""); err == nil {
		t.Fatal("空版本必须拒绝")
	}

	coreOK := CheckCompatibility(ContractKindCore, ContractVersion{1, 0}, ContractVersion{1, 3})
	if !coreOK.Compatible || coreOK.Breaking {
		t.Fatalf("核心 1.0 → 1.3 应兼容且非破坏: %+v", coreOK)
	}
	coreMajor := CheckCompatibility(ContractKindCore, ContractVersion{1, 2}, ContractVersion{2, 0})
	if coreMajor.Compatible || !coreMajor.Breaking {
		t.Fatalf("核心主版本变更必须拒绝并标记破坏: %+v", coreMajor)
	}
	coreMinorShort := CheckCompatibility(ContractKindCore, ContractVersion{1, 3}, ContractVersion{1, 2})
	if coreMinorShort.Compatible {
		t.Fatalf("核心次版本不足必须拒绝: %+v", coreMinorShort)
	}
	dynMajor := CheckCompatibility(ContractKindDynamic, ContractVersion{1, 0}, ContractVersion{2, 0})
	if !dynMajor.Compatible || !dynMajor.Breaking {
		t.Fatalf("动态层主版本变更应兼容但标记 Breaking: %+v", dynMajor)
	}
	if got := CheckCompatibility(ContractKind("unknown"), ContractVersion{1, 0}, ContractVersion{1, 0}); got.Compatible {
		t.Fatalf("未知契约层必须拒绝: %+v", got)
	}

	registry := NewContractRegistry()
	if err := registry.Declare(ContractDescriptor{Name: "market_bar", Kind: ContractKindCore, Version: ContractVersion{1, 1}}); err != nil {
		t.Fatalf("Declare 报错: %v", err)
	}
	if err := registry.Declare(ContractDescriptor{Name: "market_bar", Kind: ContractKindCore, Version: ContractVersion{1, 1}}); err == nil {
		t.Fatal("重复声明同一契约必须拒绝")
	}
	if got := registry.CheckUpgrade("market_bar", ContractVersion{1, 0}); got.Compatible {
		t.Fatalf("提供 1.0 低于声明的 1.1，必须拒绝: %+v", got)
	}
	if got := registry.CheckUpgrade("market_bar", ContractVersion{1, 1}); !got.Compatible {
		t.Fatalf("提供 1.1 应满足声明 1.1: %+v", got)
	}
	if got := registry.CheckUpgrade("undeclared", ContractVersion{1, 1}); got.Compatible {
		t.Fatalf("未声明契约不得默认放行: %+v", got)
	}
}
