package canonical

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

// 原语黄金（设计 §3.2 / §8.1 T1）：四组（对象 / 数字 / 字符串 / 排序）各一条
// 固定输入 → 固定输出字面量。字节漂移（多一个空格、换转义策略、换数字形态）
// 都会让这里红。
func TestCanonicalPrimitiveGolden(t *testing.T) {
	t.Run("object", func(t *testing.T) {
		got := Object([]Field{{"research_id", `"e-v44-2"`}, {"version", `"v1"`}, {"seed", "7"}})
		const want = `{"research_id":"e-v44-2","version":"v1","seed":7}`
		if got != want {
			t.Errorf("Object 漂移：\n got: %s\nwant: %s", got, want)
		}
		if empty := Object(nil); empty != `{}` {
			t.Errorf("空对象必须写 {}，得到 %q", empty)
		}
	})

	t.Run("number", func(t *testing.T) {
		cases := []struct {
			in   float64
			want string
		}{
			{1.234560, "1.23456"},
			{0.000300, "0.0003"},
			{50000000, "50000000"},
			{-1.25, "-1.25"},
			{0, "0"},
		}
		for _, tc := range cases {
			got, err := Number(tc.in)
			if err != nil {
				t.Fatalf("Number(%v)：%v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("Number(%v) = %q，期望 %q", tc.in, got, tc.want)
			}
			alias, err := Float(tc.in)
			if err != nil {
				t.Fatalf("Float(%v)：%v", tc.in, err)
			}
			if alias != got {
				t.Errorf("Float(%v) = %q，与 Number 的 %q 不一致（别名必须同语义）", tc.in, alias, got)
			}
		}
	})

	t.Run("string", func(t *testing.T) {
		// 标准 JSON 转义、不做 HTML 转义、去掉 Encode 的尾换行。
		got, err := String("a<b>&c \"d\"\n\te")
		if err != nil {
			t.Fatalf("String：%v", err)
		}
		const want = `"a<b>&c \"d\"\n\te"`
		if got != want {
			t.Errorf("String 漂移：\n got: %s\nwant: %s", got, want)
		}
		arr, err := StringArray([]string{"b", "a"})
		if err != nil {
			t.Fatalf("StringArray：%v", err)
		}
		if arr != `["b","a"]` {
			t.Errorf("StringArray 不得排序：得到 %s", arr)
		}
		objects := ObjectArray([]string{`{"id":1}`, `{"id":2}`})
		if objects != `[{"id":1},{"id":2}]` {
			t.Errorf("ObjectArray = %s", objects)
		}
		if ints := IntArray([]int64{7, 11}); ints != "[7,11]" {
			t.Errorf("IntArray = %s", ints)
		}
	})

	t.Run("sort", func(t *testing.T) {
		stringsIn := []string{"beta", "alpha", "gamma"}
		gotStrings := SortStrings(stringsIn)
		if want := []string{"alpha", "beta", "gamma"}; !reflect.DeepEqual(gotStrings, want) {
			t.Errorf("SortStrings = %v，期望 %v", gotStrings, want)
		}
		if want := []string{"beta", "alpha", "gamma"}; !reflect.DeepEqual(stringsIn, want) {
			t.Errorf("SortStrings 不得改入参：%v", stringsIn)
		}
		intsIn := []int64{11, 7, 3}
		gotInts := SortInt64(intsIn)
		if want := []int64{3, 7, 11}; !reflect.DeepEqual(gotInts, want) {
			t.Errorf("SortInt64 = %v，期望 %v", gotInts, want)
		}
		if want := []int64{11, 7, 3}; !reflect.DeepEqual(intsIn, want) {
			t.Errorf("SortInt64 不得改入参：%v", intsIn)
		}
	})
}

// 超过 6 位小数必须报错，**不许四舍五入**：静默取整会让两个冻结值撞同一个 hash。
func TestFloatSixDecimalReject(t *testing.T) {
	for _, v := range []float64{0.1234567, 1.2345678, 0.0000001} {
		got, err := Number(v)
		if err == nil {
			t.Errorf("Number(%v) 必须报错（7 位小数），得到 %q", v, got)
			continue
		}
		if !errors.Is(err, ErrInvalidNumber) {
			t.Errorf("Number(%v) 必须 errors.Is(ErrInvalidNumber)，得到 %v", v, err)
		}
		if _, err := Float(v); !errors.Is(err, ErrInvalidNumber) {
			t.Errorf("Float(%v) 必须与 Number 同语义，得到 %v", v, err)
		}
	}
	// 6 位整好合法（边界不能误伤）。
	if got, err := Number(0.123456); err != nil || got != "0.123456" {
		t.Errorf("Number(0.123456) = %q, %v；6 位小数必须合法", got, err)
	}
	// NaN / Inf 归同一哨兵。
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := Number(v); !errors.Is(err, ErrInvalidNumber) {
			t.Errorf("Number(%v) 必须 errors.Is(ErrInvalidNumber)，得到 %v", v, err)
		}
	}
}

// `-0` 归一为 `0`：`0.000300` 与 `0.0003`、`-0.0` 与 `0` 必须同字节。
func TestNegativeZeroNormalized(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	got, err := Number(negativeZero)
	if err != nil {
		t.Fatalf("Number(-0.0)：%v", err)
	}
	if got != "0" {
		t.Errorf("Number(-0.0) = %q，期望 %q", got, "0")
	}
	if positive, _ := Number(0); got != positive {
		t.Errorf("-0 与 +0 必须同字节：%q vs %q", got, positive)
	}
}

// 域标签必须参与 hash：同一 canonical 字节在不同标签下不得同 hash。
func TestHashDomainSeparated(t *testing.T) {
	payload := []byte(`{"same":"bytes"}`)
	first := Hash("tellurion.test.a/v1", payload)
	second := Hash("tellurion.test.b/v1", payload)
	if len(first) != 64 || len(second) != 64 {
		t.Fatalf("hash 必须是 64 位小写 hex：%q / %q", first, second)
	}
	if first == second {
		t.Errorf("域标签未参与 hash：%s", first)
	}
	if got := Hash("tellurion.test.a/v1", payload); got != first {
		t.Errorf("hash 必须确定性：%s vs %s", got, first)
	}
}
