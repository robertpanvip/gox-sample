// 井字棋状态机 —— 移植自 tncasimiro/TicTacToe-ReactNative (App.js)：
//   - tabuleiro: 9 格棋盘，null/空 = 未落子
//   - jogadorAtual: "X" / "O" 轮流
//   - vencedor: null / "X" / "O"
//   - handleClick: 空格落子 → 判胜 → 无胜则换手（胜局不再换手）
//   - verificarVencedor: 8 条连线（3 行/3 列/2 对角线）
// 逐分支对齐 RN，测试脚本用同一组落子序列对比两端结果，精确抓差异。
package main

// 9 格棋盘，0 = 空，1 = X，2 = O。
 type Board = [9]int

 type Game struct {
    cells  Board
    turn   int  // 1=X 2=O
    winner int  // 0=无 1=X 2=O
}

 func New_game() Game {
    var g Game
    g.turn = 1
    return g
}

// 8 条连线（对齐 RN combinacoes）。
func lines() [8][3]int {
    return [8][3]int{
        {0, 1, 2}, {3, 4, 5}, {6, 7, 8},
        {0, 3, 6}, {1, 4, 7}, {2, 5, 8},
        {0, 4, 8}, {2, 4, 6},
    }
}

// 判胜：返回连线赢家（1/2），无则 0。对齐 RN verificarVencedor。
 func Check_winner(c Board) int {
    lines := lines()
    for i := 0; i < 8; i++ {
        a, b, cidx := lines[i][0], lines[i][1], lines[i][2]
        if c[a] != 0 && c[a] == c[b] && c[a] == c[cidx] {
            return c[a]
        }
    }
    return 0
}

// 落子：index 0..8。对齐 RN handleClick。
// - 已占用或有赢家 → 无操作
// - 否则落子 → 判胜；有胜则记 winner，无胜则换手
 func (g *Game) Play(index int) {
    if index < 0 || index > 8 { return }
    if g.cells[index] != 0 || g.winner != 0 { return }
    g.cells[index] = g.turn
    w := Check_winner(g.cells)
    if w != 0 {
        g.winner = w
    } else {
        if g.turn == 1 { g.turn = 2 } else { g.turn = 1 }
    }
}

// 平局：9 格填满且无赢家。
 func (g *Game) Is_draw() bool {
    if g.winner != 0 { return false }
    for i := 0; i < 9; i++ {
        if g.cells[i] == 0 { return false }
    }
    return true
}

// 重开：对齐 RN reiniciarJogo。
 func (g *Game) Reset() {
    g.cells = Board{}
    g.turn = 1
    g.winner = 0
}
