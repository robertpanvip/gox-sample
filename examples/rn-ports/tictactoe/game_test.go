package main

import "testing"

// 对比测试：oracle 完全从 tncasimiro/TicTacToe-ReactNative 的 App.js 推导，
// 不引用 GX 实现。RN 棋盘 null/空="X"/"O"，这里映射 0/1/2；
// handleClick 语义：已占用或有 winner 直接 return，否则落子→判胜→换手。
type rnStep struct {
	index int
	turn  string // 落子方 "X"/"O"（oracle 期望）
	cell  string // 落子后该格值
}

// rnOracle 用 RN 源码逻辑独立模拟，返回最终棋盘与赢家。
func rnOracle(moves []int) (cells [9]string, winner string) {
	for i := range cells {
		cells[i] = ""
	}
	turn := "X"
	winner = ""
	lines := [8][3]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
		{0, 4, 8}, {2, 4, 6},
	}
	check := func() string {
		for _, l := range lines {
			a, b, c := cells[l[0]], cells[l[1]], cells[l[2]]
			if a != "" && a == b && a == c {
				return a
			}
		}
		return ""
	}
	for _, idx := range moves {
		if idx < 0 || idx > 8 || cells[idx] != "" || winner != "" {
			continue
		}
		cells[idx] = turn
		if w := check(); w != "" {
			winner = w
		} else if turn == "X" {
			turn = "O"
		} else {
			turn = "X"
		}
	}
	return
}

func gxBoard(cells Board) [9]string {
	out := [9]string{}
	for i, v := range cells {
		switch v {
		case 1:
			out[i] = "X"
		case 2:
			out[i] = "O"
		}
	}
	return out
}

func TestTicTacToe_Parity(t *testing.T) {
	cases := []struct {
		name  string
		moves []int
	}{
		{"X 顶行获胜", []int{0, 3, 1, 4, 2}},
		{"O 对角获胜", []int{0, 4, 1, 5, 7, 8}},
		{"平局全填满", []int{0, 1, 2, 4, 3, 5, 7, 6, 8}},
		{"重复落子被忽略", []int{0, 0, 0, 1}},
		{"胜后继续落子无效", []int{0, 3, 1, 4, 2, 5, 6}},
		{"竖列获胜", []int{2, 5, 4, 6, 7}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantCells, wantWinner := rnOracle(tc.moves)
			g := New_game()
			// Game 是值类型，First Play 需要用指针接收者：取地址。
			gp := &g
			for _, idx := range tc.moves {
				gp.Play(idx)
			}
			gotCells := gxBoard(g.cells)
			for i := 0; i < 9; i++ {
				if gotCells[i] != wantCells[i] {
					t.Errorf("格子[%d]: GX=%q RN=%q (moves=%v)", i, gotCells[i], wantCells[i], tc.moves)
				}
			}
			var gotWinner string
			switch g.winner {
			case 1:
				gotWinner = "X"
			case 2:
				gotWinner = "O"
			}
			if gotWinner != wantWinner {
				t.Errorf("赢家: GX=%q RN=%q (moves=%v)", gotWinner, wantWinner, tc.moves)
			}
		})
	}
}

func TestTicTacToe_DrawReset(t *testing.T) {
	g := New_game()
	for _, idx := range []int{0, 1, 2, 4, 3, 5, 7, 6, 8} {
		g.Play(idx)
	}
	if !g.Is_draw() {
		t.Errorf("平局棋盘应 is_draw=true, winner=%d cells=%v", g.winner, g.cells)
	}
	g.Reset()
	if g.Is_draw() || g.winner != 0 || g.turn != 1 {
		t.Errorf("reset 后应回到初始: winner=%d turn=%d cells=%v", g.winner, g.turn, g.cells)
	}
	for i := 0; i < 9; i++ {
		if g.cells[i] != 0 {
			t.Errorf("reset 后格子[%d]=%d, want 0", i, g.cells[i])
		}
	}
}
