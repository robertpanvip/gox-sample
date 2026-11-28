// Calculator 计算状态机 —— 移植自 React Native Windows 官方示例：
// microsoft/react-native-windows-samples/samples/Calculator/{fabric,csharp}/App.tsx
// (MIT License, Copyright (c) Microsoft Corporation)
//
// 逻辑逐分支对齐 RN 版（包括 RN 版自身的语义细节：
// - 显示值始终是 String(Number(text))，前导零/末尾点由 Number 规范化
// - CE 只清当前输入，C 清栈+待运算+当前输入
// - 小数点按下先置标志，等下一个数字键才真正追加 "."
// - 连续运算：computeAndUpdate 在下次运算符/等号时才结算上一次
// - 等号后 stackValue 清零，但 pendingOperator 保留（RN 原样）
// 这样测试脚本可以用同一组按键序列对比两端显示值，精确抓出移植/实现差异。
package main

import "math"
import "strconv"
import "strings"

// 运算符集合（对齐 RN enum operators）。
 const Op_clear_entry = "CE"
 const Op_clear = "C"
 const Op_backspace = "⌫"
 const Op_decimal = "."
 const Op_sign = "±"
 const Op_add = "+"
 const Op_subtract = "−"
 const Op_multiply = "×"
 const Op_divide = "÷"
 const Op_equals = "="

// calc_state 是 RN 版模块级 var calc 的直接移植。
 type Calc_state struct {
    stack_value float64
    pending_operator string
    decimal_pressed bool
    showing_previous_result bool
}

 func New_calc() *Calc_state {
    return &Calc_state{stack_value: math.NaN(), pending_operator: "", decimal_pressed: false, showing_previous_result: false}
}

// display_number 复刻 JS String(Number(text))：用 strconv 格式化整数去掉 .0，
// 与 JS Number→String 的常规十进制表示一致（覆盖示例涉及的所有有限值）。
// 注意：JS String(Infinity)="Infinity" / String(-Infinity)="-Infinity"，
// 只有 NaN 才是 "NaN"——除零场景必须区分，否则 9÷0 会错显成 NaN（对比测试抓到）。
func display_number(v float64) string {
    if math.IsNaN(v) { return "NaN" }
    if math.IsInf(v, 1) { return "Infinity" }
    if math.IsInf(v, -1) { return "-Infinity" }
    if v == math.Trunc(v) && math.Abs(v) < 1e21 {
        return strconv.FormatInt(int64(v), 10)
    }
    s := strconv.FormatFloat(v, 'g', -1, 64)
    // JS 对 <1e-6 用指数 e-7 表示；Go 'g' 用 e-07，去掉多余 0 对齐。
    if i := strings.Index(s, "e-0"); i >= 0 {
        s = s[:i+2] + s[i+3:]
    }
    return s
}

// clear_entry 对齐 RN clearEntry()：decimal/showing 标志复位，显示 0。
 func (c *Calc_state) Clear_entry() string {
    c.decimal_pressed = false
    c.showing_previous_result = false
    return "0"
}

// compute_and_update 对齐 RN computeAndUpdate(nextOperator)：
// 栈有值时按 pending 运算符合算，否则把当前显示压栈；然后设置新 pending。
 func (c *Calc_state) Compute_and_update(next_operator string, display float64) {
    if !math.IsNaN(c.stack_value) {
        o1 := c.stack_value
        o2 := display
        switch c.pending_operator {
        case Op_add: o1 = o1 + o2
        case Op_subtract: o1 = o1 - o2
        case Op_multiply: o1 = o1 * o2
        case Op_divide: o1 = o1 / o2
        }
        c.stack_value = o1
    } else {
        c.stack_value = display
    }
    c.pending_operator = next_operator
    c.showing_previous_result = true
}

// button_press 对齐 RN App.buttonPress(btn)：入参当前显示文本，返回新显示文本。
 func (c *Calc_state) Button_press(btn string, text string) string {
    n, finite := parse_finite(text)
    switch btn {
    case Op_clear_entry:
        return c.Clear_entry()
    case Op_clear:
        c.stack_value = math.NaN()
        c.pending_operator = ""
        return c.Clear_entry()
    case Op_backspace:
        if c.decimal_pressed {
            c.decimal_pressed = false
            return text
        }
        if finite {
            t := text[:len(text)-1]
            if len(t) == 0 {
                t = "0"
            } else if strings.HasSuffix(t, Op_decimal) {
                t = t[:len(t)-1]
            }
            return t
        }
        return text
    case Op_decimal:
        if finite && !c.decimal_pressed && !strings.Contains(text, Op_decimal) {
            c.decimal_pressed = true
        }
        return text
    case Op_sign:
        if finite {
            return display_number(-n)
        }
        return text
    case Op_add, Op_subtract, Op_multiply, Op_divide:
        if finite {
            c.Compute_and_update(btn, n)
            return display_number(c.stack_value)
        }
        return text
    case Op_equals:
        if finite {
            c.Compute_and_update(btn, n)
            result := display_number(c.stack_value)
            c.stack_value = math.NaN()
            return result
        }
        return text
    default:
        // 数字键：RN 用 !isNaN(Number(btn)) 判定（含 "0".."9"）。
        if is_digit_button(btn) && finite {
            t := text
            if c.showing_previous_result {
                t = "0"
                c.showing_previous_result = false
            }
            if c.decimal_pressed {
                t += "."
                c.decimal_pressed = false
            }
            t += btn
            vn, _ := parse_finite(t)
            return display_number(vn)
        }
        return text
    }
}

// parse_finite 复刻 JS isFinite(Number(text))：空串 → 0（JS Number("")===0）。
func parse_finite(s string) (float64, bool) {
    if s == "" { return 0, true }
    v, err := strconv.ParseFloat(s, 64)
    if err != nil { return 0, false }
    return v, !math.IsNaN(v) && !math.IsInf(v, 0)
}

func is_digit_button(s string) bool {
    return len(s) == 1 && s[0] >= '0' && s[0] <= '9'
}
