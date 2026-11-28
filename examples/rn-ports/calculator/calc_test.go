// RN↔GX 功能对比测试：Calculator
//
// 参考实现（oracle）来自 React Native Windows 官方示例源码逐分支推导：
// microsoft/react-native-windows-samples/samples/Calculator/fabric/App.tsx
// 每组用例是「按键序列 → 期望显示值」。期望值由 RN 源码的 buttonPress 语义
// 手算（并在注释里标注 RN 语义关键点），不引用 GX 实现，因此能抓出移植差异。
package main

import (
	"testing"
)

type step struct {
	btn  string
	want string
}

// runSeq 用给定按键序列驱动被测状态机，逐步返回显示值。
func runSeq(c *Calc_state, seq []string) []string {
	text := "0"
	out := make([]string, 0, len(seq))
	for _, b := range seq {
		text = c.Button_press(b, text)
		out = append(out, text)
	}
	return out
}

func checkSeq(t *testing.T, name string, seq []string, want []string) {
	t.Helper()
	c := New_calc()
	got := runSeq(c, seq)
	if len(got) != len(want) {
		t.Fatalf("%s: 步数不符 got=%d want=%d", name, len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%s step %d (btn=%q): got %q, RN wants %q; full seq=%v",
				name, i+1, seq[i], got[i], want[i], got)
		}
	}
}

func TestRNCalculator_PortCases(t *testing.T) {
	cases := []struct {
		name string
		seq  []string
		want []string
	}{
		{
			name: "基本加法 7+8=",
			// RN: 数字键 String(Number("7"+"8"))="78"；+ 压栈 7 显示 7；
			// 8 因 showingPreviousResult 重置为 "8"；= 结算 7+8=15。
			seq:  []string{"7", "+", "8", "="},
			want: []string{"7", "7", "8", "15"},
		},
		{
			name: "连续运算 2+3×4=",
			// RN: 2 + 3 → 按 × 时先结算 2+3=5（pending=×），再 4 → = 得 20。
			seq:  []string{"2", "+", "3", "×", "4", "="},
			want: []string{"2", "2", "3", "5", "4", "20"},
		},
		{
			name: "减法与负数 5−8=",
			seq:  []string{"5", "−", "8", "="},
			want: []string{"5", "5", "8", "-3"},
		},
		{
			name: "除法 9÷2=",
			seq:  []string{"9", "÷", "2", "="},
			want: []string{"9", "9", "2", "4.5"},
		},
		{
			name: "除零 9÷0= → RN JS 得 Infinity → String=Infinity",
			// RN: 9÷0 在 JS 里是 Infinity，setState(number) 后 React 渲染
			// String(Infinity)="Infinity"。GX 移植版若把 Inf 归成 NaN 就会错。
			seq:  []string{"9", "÷", "0", "="},
			want: []string{"9", "9", "0", "Infinity"},
		},
		{
			name: "小数点 1.5：点先置标志，再数字才追加",
			// RN: "." 不改 displayText（仍 "1"），只置 decimalPressed；
			// 按 "5" 才拼成 "1.5"，String(Number("1.5"))="1.5"。
			seq:  []string{"1", ".", "5"},
			want: []string{"1", "1", "1.5"},
		},
		{
			name: "重复小数点被忽略 1..2",
			seq:  []string{"1", ".", ".", "2"},
			want: []string{"1", "1", "1", "1.2"},
		},
		{
			name: "退格 123⌫⌫、退到空回 0",
			seq:  []string{"1", "2", "3", "⌫", "⌫", "⌫", "⌫"},
			want: []string{"1", "12", "123", "12", "1", "0", "0"},
		},
		{
			name: "退格先吃小数点 1.⌫",
			// RN: decimalPressed=true 时 ⌫ 只清标志、不改文本；
			// 因为 "." 从未真正进入 displayText，所以文本仍是 "1"。
			seq:  []string{"1", ".", "⌫"},
			want: []string{"1", "1", "1"},
		},
		{
			name: "正负号 ±：12 → -12 → 12",
			seq:  []string{"1", "2", "±", "±"},
			want: []string{"1", "12", "-12", "12"},
		},
		{
			name: "CE 只清输入：7+8 CE 2 =",
			// RN: CE 调 clearEntry，只把 displayText=0 并清 decimal/showing；
			// stackValue(7) 与 pending(+) 保留，所以接着 2 = 得 9。
			seq:  []string{"7", "+", "8", "CE", "2", "="},
			want: []string{"7", "7", "8", "0", "2", "9"},
		},
		{
			name: "C 全清：7+8 C 2 =",
			seq:  []string{"7", "+", "8", "C", "2", "="},
			want: []string{"7", "7", "8", "0", "2", "2"},
		},
		{
			name: "等号后连续等号：2+3= =（pending 保留 =）",
			// RN: 第一次 = 结算 2+3=5 并 stackValue=NaN，但 pendingOperator 仍是 "="；
			// 第二次 = 时 stackValue 为 NaN → 压栈当前 5，pending="="，显示 5。
			seq:  []string{"2", "+", "3", "=", "="},
			want: []string{"2", "2", "3", "5", "5"},
		},
		{
			name: "等号后直接数字：2+3=9 → showingPreviousResult 使 9 覆盖",
			seq:  []string{"2", "+", "3", "=", "9"},
			want: []string{"2", "2", "3", "5", "9"},
		},
		{
			name: "前导零规范化：0007 → 0,0,0,7",
			// RN: 每步 String(Number(text))，"00"→0，"0007"→7。
			seq:  []string{"0", "0", "0", "7"},
			want: []string{"0", "0", "0", "7"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { checkSeq(t, c.name, c.seq, c.want) })
	}
}
