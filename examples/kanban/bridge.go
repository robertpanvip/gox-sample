package main

import (
	"fmt"
	"strings"

	rb "github.com/gox-projects/gox-backend/rust/go"
	"github.com/robertpanvip/gox-core/runtime/signal"
	"github.com/robertpanvip/gox-core/runtime/scene"
)

// fmtNum 把像素坐标转成绝对定位 left/top 可解析的数字字符串。
func fmtNum(v float64) string { return fmt.Sprintf("%.0f", v) }

// ---- GX 侧直接调用的无参 signal getter / setter ----

func boards() []Board          { return store.Boards() }
func activeID() string         { return store.ActiveID() }
func search() string           { return store.Search() }
func theme() string            { return store.Theme() }
func setTheme(v string)        { store.Theme(v) }
func setSearch(v string)       { store.Search(v) }
func dragOverCol() string      { return store.DragOverCol() }
func draggingCard() string     { return store.DraggingCard() }
func dragKind() string         { return store.DragKind() }
func dragLabel() string        { return store.DragLabel() }
func dragColor() string        { return store.DragColor() }
func dragPX() float64          { return store.DragPX() }
func dragPY() float64          { return store.DragPY() }

// 抓取点相对卡片左上角的固定偏移：让卡片以鼠标为中心偏上抬起，视觉自然。
const dragGrabDX = 112.0
const dragGrabDY = 28.0

// dragLeft/dragTop：整卡拖拽影像（挂在根容器的浮层）的绝对定位坐标。
// 浮层的 left/top 跟随鼠标；非拖拽时浮层不渲染，这两个值不参与布局。
func dragLeft() string {
	return fmtNum(store.DragPX() - dragGrabDX)
}
func dragTop() string {
	return fmtNum(store.DragPY() - dragGrabDY)
}

// ---- 重命名（修改标题）----
func doRenameBoard(title string)           { if title != "" { renameBoard(title) } }
func doRenameColumn(colID, title string)    { if title != "" { renameColumn(colID, title) } }
func doRenameCard(colID, cardID, name string) { if name != "" { updateCard(colID, cardID, func(c *Card) { c.Name = name }) } }

// doCycleRenameBoard 点击 ✎ 轮换看板标题（无需 IME 的真实交互，便于演示）。
func doCycleRenameBoard(id, cur string) {
	names := []string{"产品研发", "迭代计划", "季度目标", "项目看板", "我的工作台"}
	next := cur
	for i, n := range names {
		if n == cur {
			next = names[(i+1)%len(names)]
			break
		}
	}
	if next == cur {
		next = names[0]
	}
	store.ActiveID(id)
	renameBoard(next)
}

// doCycleRenameColumn 点击列标题 ✎ 轮换列名。
func doCycleRenameColumn(colID, cur string) {
	names := []string{"待办", "进行中", "待验收", "已完成", "新建分组"}
	next := names[0]
	for i, n := range names {
		if n == cur {
			next = names[(i+1)%len(names)]
			break
		}
	}
	renameColumn(colID, next)
}

func activeBoard() Board { b, _ := store.activeBoard(); return b }

// displayColumns 按当前搜索词过滤卡片后的列（响应式：For 每次重绘读取）。
func displayColumns() []Column {
	b, _ := store.activeBoard()
	q := store.Search()
	out := make([]Column, 0, len(b.Columns))
	for _, c := range b.Columns {
		fc := c
		fc.Cards = nil
		for _, k := range c.Cards {
			if q == "" || strings.Contains(strings.ToLower(k.Name), strings.ToLower(q)) ||
				strings.Contains(strings.ToLower(k.Description), strings.ToLower(q)) {
				fc.Cards = append(fc.Cards, k)
			}
		}
		out = append(out, fc)
	}
	return out
}

func boardColumns() []Column {
	b, _ := store.activeBoard()
	return b.Columns
}

// ---- 图标：不依赖 emoji 字体（精简环境无 emoji 字形会显示豆腐块）----
// 用固定色板 + 看板序号字母渲染彩色几何徽标，跨平台零字形依赖。
var boardPalette = []string{"#4f8cff", "#3fb950", "#bc8cff", "#f0883e", "#f85149", "#39c5cf"}

func boardIconColor(id string) string {
	b, _ := store.activeBoard()
	_ = b
	bs := store.Boards()
	for i, bd := range bs {
		if bd.ID == id {
			return boardPalette[i%len(boardPalette)]
		}
	}
	return boardPalette[0]
}

func boardIconLetter(id string) string {
	bs := store.Boards()
	for i, bd := range bs {
		if bd.ID == id {
			return string(rune('A' + i%26))
		}
	}
	return "A"
}

// ---- 原生拖拽：dataTransfer 真正经 backend 往返 ----
// dragBegin 在 onDragStart 里调用：写 backend dataTransfer 槽 + 高亮拖拽源 + 启动跟随预览。
func dragBeginCard(e scene.EventContext, colID, cardID, name, color string) {
	rb.SetDragPayload(dragPayloadCard(colID, cardID))
	beginCardDrag(colID, cardID, eventX(e), eventY(e))
}

// visibleCards：拖拽中把被拎起的卡片从列表过滤掉，让后面卡片流动填补空位。
func visibleCards(col Column) []Card {
	dragID := store.DraggingCard()
	if dragID == "" {
		return col.Cards
	}
	out := make([]Card, 0, len(col.Cards))
	for _, k := range col.Cards {
		if k.ID != dragID {
			out = append(out, k)
		}
	}
	return out
}

func dragCard() Card       { return store.DragCard() }
func dragFromCol() string  { return store.DragFromCol() }

func dragBeginColumn(e scene.EventContext, colID, title string) {
	rb.SetDragPayload(dragPayloadColumn(colID))
	setDragVisual("", "")
	beginDragPreview("column", title, "#4f8cff", eventX(e), eventY(e))
}

func eventX(e scene.EventContext) float64 {
	if e.Synthetic != nil {
		return e.Synthetic.X
	}
	return 0
}
func eventY(e scene.EventContext) float64 {
	if e.Synthetic != nil {
		return e.Synthetic.Y
	}
	return 0
}

// dragOver 在 onDragOver 里调用：高亮当前放置目标列，并用事件实时坐标移动跟随预览卡片。
func dragOver(e scene.EventContext, colID string) {
	store.DragOverCol(colID)
	moveDragPreview(eventX(e), eventY(e))
}

// dragDropCard 在列的 onDrop 里调用：从合成事件读回 backend 透传的 dataTransfer，
// 解析源卡片并移动到目标列末尾。返回是否成功放置了卡片。
func dragDropCard(e scene.EventContext, toCol string) bool {
	dt := ""
	if e.Synthetic != nil {
		dt = e.Synthetic.DataTransfer()
	}
	p, ok := parseDragPayload(dt)
	if !ok || p.Type != "card" {
		rb.SetDragPayload("") // 清空 backend 会话，避免跨次拖拽残留。
		clearDragVisual()
		return false
	}
	moveCard(p.Col, p.Card, toCol, -1)
	rb.SetDragPayload("")
	clearDragVisual()
	return true
}

// dragDropColumn 在 onDrop 里处理列拖拽：把源列移动到目标列位置。
func dragDropColumn(e scene.EventContext, toCol string) bool {
	dt := ""
	if e.Synthetic != nil {
		dt = e.Synthetic.DataTransfer()
	}
	p, ok := parseDragPayload(dt)
	if !ok || p.Type != "column" || p.Col == toCol {
		rb.SetDragPayload("")
		clearDragVisual()
		return false
	}
	b, idx := store.activeBoard()
	toIdx := -1
	for i, c := range b.Columns {
		if c.ID == toCol {
			toIdx = i
			break
		}
	}
	_ = idx
	if toIdx >= 0 {
		moveColumn(p.Col, toIdx)
	}
	rb.SetDragPayload("")
	clearDragVisual()
	return true
}

// handleDrop 是列 onDrop 的统一入口：按 dataTransfer 载荷类型分派卡片移动或列重排。
func handleDrop(e scene.EventContext, toCol string) {
	dt := ""
	if e.Synthetic != nil {
		dt = e.Synthetic.DataTransfer()
	}
	p, ok := parseDragPayload(dt)
	if !ok {
		rb.SetDragPayload("")
		clearDragVisual()
		return
	}
	switch p.Type {
	case "card":
		moveCard(p.Col, p.Card, toCol, -1)
	case "column":
		if p.Col != toCol {
			b, _ := store.activeBoard()
			for i, c := range b.Columns {
				if c.ID == toCol {
					moveColumn(p.Col, i)
					break
				}
			}
		}
	}
	rb.SetDragPayload("")
	clearDragVisual()
}

// dragEnd 在 onDragEnd 里调用：无论是否放置，清理视觉高亮并清空 backend 载荷。
func dragEnd() {
	rb.SetDragPayload("")
	clearDragVisual()
}

// dragDropFromBackend 供离屏录制/验证使用：从 backend 读回 dataTransfer（真正往返），
// 构造与真实 wire 等价的合成事件，再交给 handleDrop。这正是生产链路
// 「dragBegin 写入 → Rust 事件回投 → handleDrop 读取」的离线等价形式。
func dragDropFromBackend(toCol string) {
	ctx := scene.EventContext{
		Synthetic: &scene.SyntheticEvent{Type: scene.EvDrop, NativeName: "onDrop"},
	}
	ctx.Synthetic.SetData(scene.EventFieldDataTransfer, rb.GetDragPayload())
	handleDrop(ctx, toCol)
}

func cardCount(b Board) int {
	n := 0
	for _, c := range b.Columns {
		n += len(c.Cards)
	}
	return n
}

type doneCount struct{ Done, Total int }

func taskDone(c Card) doneCount {
	d := doneCount{Total: len(c.Tasks)}
	for _, t := range c.Tasks {
		if t.Finished {
			d.Done++
		}
	}
	return d
}

func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

// 场景树构建入口：供桌面与离屏共用（等价于 main.gx 的 KanbanApp 转译产物）。
func build() any {
	return p_KanbanApp(scene.Props{})
}

// signal.Batch 打包多个写操作，减少重绘。
func batch(fn func()) { signal.Batch(fn) }
