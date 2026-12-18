package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/robertpanvip/gox-core/runtime/signal"
)

// ---- 数据模型（参考 Kanri 的 kanban-types，clean-room 重写）----

type Task struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Finished bool   `json:"finished"`
}

type Tag struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Color string `json:"color"`
}

type Card struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Color       string    `json:"color"`
	DueDate     string    `json:"dueDate,omitempty"`
	Tags        []Tag     `json:"tags"`
	Tasks       []Task    `json:"tasks"`
}

type Column struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Cards []Card `json:"cards"`
}

type Board struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Columns []Column `json:"columns"`
	Tags   []Tag    `json:"tags"`
	Emoji  string   `json:"emoji"`
}

var idSeq int

func newID(prefix string) string {
	idSeq++
	return prefix + "-" + time.Now().Format("150405.000") + "-" + itoa(idSeq)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// ---- 全局响应式状态 ----

type Store struct {
	mu sync.Mutex

	Boards   signal.Signal[[]Board]
	ActiveID signal.Signal[string]
	Search   signal.Signal[string]
	Theme    signal.Signal[string] // "dark" / "light"
	Toast    signal.Signal[string]

	// 原生拖拽会话状态（视觉反馈）。DragOverCol=当前高亮的放置列 id；
	// DraggingCard=正在拖拽的卡片 id。数据变更仍由 moveCard/moveColumn 完成。
	DragOverCol  signal.Signal[string]
	DraggingCard signal.Signal[string]
	// 拖拽会话（整卡影像）。DragPX/DragPY=鼠标实时坐标；
	// DragCard/DragFromCol=被拎起的整卡数据与来源列；DragKind=""/"card"/"column"。
	DragPX      signal.Signal[float64]
	DragPY      signal.Signal[float64]
	DragLabel   signal.Signal[string]
	DragColor   signal.Signal[string]
	DragKind    signal.Signal[string]
	DragCard    signal.Signal[Card]
	DragFromCol signal.Signal[string]

	dataDir string
}

var store *Store

func initStore() *Store {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "gox-kanban")
	_ = os.MkdirAll(dir, 0755)

	s := &Store{
		Boards:       signal.New([]Board{}),
		ActiveID:     signal.New(""),
		Search:       signal.New(""),
		Theme:        signal.New("dark"),
		Toast:        signal.New(""),
		DragOverCol:  signal.New(""),
		DraggingCard: signal.New(""),
		DragPX:       signal.New(float64(0)),
		DragPY:       signal.New(float64(0)),
		DragLabel:    signal.New(""),
		DragColor:    signal.New(""),
		DragKind:     signal.New(""),
		DragCard:     signal.New(Card{}),
		DragFromCol:  signal.New(""),
		dataDir:      dir,
	}
	// 录制模式强制使用干净种子数据，避免磁盘持久化导致累积。
	if os.Getenv("GX_KANBAN_FRESH") == "1" || !s.load() {
		s.Boards(seedBoards())
	}
	bs := s.Boards()
	if len(bs) > 0 {
		s.ActiveID(bs[0].ID)
	}
	store = s
	return s
}

func (s *Store) file() string { return filepath.Join(s.dataDir, "boards.json") }

func (s *Store) load() bool {
	b, err := os.ReadFile(s.file())
	if err != nil {
		return false
	}
	var bs []Board
	if json.Unmarshal(b, &bs) != nil || len(bs) == 0 {
		return false
	}
	s.Boards(bs)
	return true
}

func (s *Store) save() {
	b, err := json.MarshalIndent(s.Boards(), "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(s.file(), b, 0644)
}

// ---- 派生：当前看板 ----

func (s *Store) activeBoard() (Board, int) {
	bs := s.Boards()
	id := s.ActiveID()
	for i, b := range bs {
		if b.ID == id {
			return b, i
		}
	}
	if len(bs) > 0 {
		return bs[0], 0
	}
	return Board{}, -1
}

// deepCopyBoards 深拷贝整棵 Board 树（Board→Column→Card→Tag/Task）。
// signal 用 reflect.DeepEqual 比较新旧值：若原地修改 s.Boards() 返回切片的
// 元素，会连同 signal 内部保存的"旧值"一起改掉，导致 DeepEqual 相等而跳过
// 标脏，场景树不重建（拖拽/增删改画面不刷新的根因）。必须在**独立副本**上
// 修改后再写回，旧值保持不变才能触发响应式更新。
func deepCopyBoards(src []Board) []Board {
	out := make([]Board, len(src))
	for i := range src {
		b := src[i]
		b.Columns = make([]Column, len(src[i].Columns))
		for j := range src[i].Columns {
			c := src[i].Columns[j]
			c.Cards = make([]Card, len(src[i].Columns[j].Cards))
			for k := range src[i].Columns[j].Cards {
				card := src[i].Columns[j].Cards[k]
				card.Tags = append([]Tag(nil), src[i].Columns[j].Cards[k].Tags...)
				card.Tasks = append([]Task(nil), src[i].Columns[j].Cards[k].Tasks...)
				c.Cards[k] = card
			}
			b.Columns[j] = c
		}
		b.Tags = append([]Tag(nil), src[i].Tags...)
		out[i] = b
	}
	return out
}

func mutateBoard(fn func(*Board)) {
	s := store
	s.mu.Lock()
	defer s.mu.Unlock()
	// 在独立深拷贝上修改，signal 里的旧值不受影响 → DeepEqual 必不相等 → 触发刷新。
	fresh := deepCopyBoards(s.Boards())
	_, idx := s.activeBoard()
	if idx < 0 {
		return
	}
	fn(&fresh[idx])
	s.Boards(fresh)
	s.save()
}

// ---- 增删改 ----

func addBoard(title, emoji string) {
	s := store
	s.mu.Lock()
	defer s.mu.Unlock()
	bs := s.Boards()
	b := Board{ID: newID("b"), Title: title, Emoji: emoji, Columns: []Column{}}
	bs = append(bs, b)
	s.Boards(bs)
	s.ActiveID(b.ID)
	s.save()
}

func selectBoard(id string) { store.ActiveID(id) }
func removeBoard(id string) {
	s := store
	s.mu.Lock()
	defer s.mu.Unlock()
	bs := s.Boards()
	out := bs[:0]
	for _, b := range bs {
		if b.ID != id {
			out = append(out, b)
		}
	}
	fresh := make([]Board, len(out)); copy(fresh, out)
	s.Boards(fresh)
	if s.ActiveID() == id && len(out) > 0 {
		s.ActiveID(out[0].ID)
	}
	s.save()
}

func renameBoard(title string) {
	mutateBoard(func(b *Board) { b.Title = title })
}

func addColumn(title string) {
	mutateBoard(func(b *Board) {
		b.Columns = append(b.Columns, Column{ID: newID("c"), Title: title, Cards: []Card{}})
	})
}

func renameColumn(colID, title string) {
	mutateBoard(func(b *Board) {
		for i := range b.Columns {
			if b.Columns[i].ID == colID {
				b.Columns[i].Title = title
			}
		}
	})
}

func removeColumn(colID string) {
	mutateBoard(func(b *Board) {
		out := b.Columns[:0]
		for _, c := range b.Columns {
			if c.ID != colID {
				out = append(out, c)
			}
		}
		b.Columns = out
	})
}

func addCard(colID, name string) {
	mutateBoard(func(b *Board) {
		for i := range b.Columns {
			if b.Columns[i].ID == colID {
				card := Card{ID: newID("k"), Name: name, Tags: []Tag{}, Tasks: []Task{}}
				b.Columns[i].Cards = append(b.Columns[i].Cards, card)
			}
		}
	})
}

func updateCard(colID, cardID string, fn func(*Card)) {
	mutateBoard(func(b *Board) {
		for i := range b.Columns {
			if b.Columns[i].ID != colID {
				continue
			}
			for j := range b.Columns[i].Cards {
				if b.Columns[i].Cards[j].ID == cardID {
					fn(&b.Columns[i].Cards[j])
				}
			}
		}
	})
}

func removeCard(colID, cardID string) {
	mutateBoard(func(b *Board) {
		for i := range b.Columns {
			if b.Columns[i].ID != colID {
				continue
			}
			out := b.Columns[i].Cards[:0]
			for _, c := range b.Columns[i].Cards {
				if c.ID != cardID {
					out = append(out, c)
				}
			}
			b.Columns[i].Cards = out
		}
	})
}

func toggleTask(colID, cardID, taskID string) {
	updateCard(colID, cardID, func(c *Card) {
		for i := range c.Tasks {
			if c.Tasks[i].ID == taskID {
				c.Tasks[i].Finished = !c.Tasks[i].Finished
			}
		}
	})
}

func addTask(colID, cardID, name string) {
	updateCard(colID, cardID, func(c *Card) {
		c.Tasks = append(c.Tasks, Task{ID: newID("t"), Name: name})
	})
}

// 拖拽移动：fromCol/fromIdx -> toCol/toIdx(-1=末尾)
func moveCard(fromCol, cardID, toCol string, toIdx int) {
	mutateBoard(func(b *Board) {
		var card Card
		fi, ci := -1, -1
		for i := range b.Columns {
			if b.Columns[i].ID == fromCol {
				for j := range b.Columns[i].Cards {
					if b.Columns[i].Cards[j].ID == cardID {
						card = b.Columns[i].Cards[j]
						fi, ci = i, j
					}
				}
			}
		}
		if fi < 0 {
			return
		}
		b.Columns[fi].Cards = append(b.Columns[fi].Cards[:ci], b.Columns[fi].Cards[ci+1:]...)
		for i := range b.Columns {
			if b.Columns[i].ID == toCol {
				cards := b.Columns[i].Cards
				if toIdx < 0 || toIdx > len(cards) {
					toIdx = len(cards)
				}
				cards = append(cards, Card{})
				copy(cards[toIdx+1:], cards[toIdx:])
				cards[toIdx] = card
				b.Columns[i].Cards = cards
			}
		}
	})
}

// ---- 原生拖拽会话（dataTransfer 载荷编解码 + 视觉高亮）----

// dragPayloadCard / dragPayloadColumn 生成写入 backend dataTransfer 槽的 JSON。
func dragPayloadCard(colID, cardID string) string {
	b, _ := json.Marshal(map[string]string{
		"type": "card", "col": colID, "card": cardID,
	})
	return string(b)
}

func dragPayloadColumn(colID string) string {
	b, _ := json.Marshal(map[string]string{
		"type": "column", "col": colID,
	})
	return string(b)
}

type dragPayload struct {
	Type string `json:"type"`
	Col  string `json:"col"`
	Card string `json:"card"`
}

func parseDragPayload(s string) (dragPayload, bool) {
	var p dragPayload
	if json.Unmarshal([]byte(s), &p) != nil || p.Col == "" {
		return dragPayload{}, false
	}
	return p, true
}

func setDragVisual(cardID, overCol string) {
	store.DraggingCard(cardID)
	store.DragOverCol(overCol)
}

func clearDragVisual() {
	store.DraggingCard("")
	store.DragOverCol("")
	store.DragKind("")
	store.DragCard(Card{})
	store.DragFromCol("")
}

// beginDragPreview 在 onDragStart 时记录被拖卡片/列的文案与色条，并给予初始坐标。
func beginDragPreview(kind, label, color string, x, y float64) {
	store.DragKind(kind)
	store.DragLabel(label)
	store.DragColor(color)
	store.DragPX(x)
	store.DragPY(y)
}

// beginCardDrag 抓起整卡：记录完整卡片数据与来源列，供根容器浮层渲染飞起的整卡。
func beginCardDrag(colID, cardID string, x, y float64) {
	b, _ := store.activeBoard()
	var c Card
	found := false
	for _, col := range b.Columns {
		if col.ID != colID {
			continue
		}
		for _, k := range col.Cards {
			if k.ID == cardID {
				c = k
				found = true
				break
			}
		}
	}
	if !found {
		return
	}
	store.DragCard(c)
	store.DragFromCol(colID)
	store.DraggingCard(cardID)
	store.DragKind("card")
	store.DragPX(x)
	store.DragPY(y)
}

// moveDragPreview 在 onDragOver 时用事件携带的实时鼠标坐标更新预览位置。
// 坐标字符串由 bridge 解析为 float；这里直接接收数值。
func moveDragPreview(x, y float64) {
	store.DragPX(x)
	store.DragPY(y)
}

func moveColumn(colID string, toIdx int) {
	mutateBoard(func(b *Board) {
		fi := -1
		for i, c := range b.Columns {
			if c.ID == colID {
				fi = i
			}
		}
		if fi < 0 {
			return
		}
		col := b.Columns[fi]
		cols := append(b.Columns[:fi], b.Columns[fi+1:]...)
		if toIdx < 0 || toIdx > len(cols) {
			toIdx = len(cols)
		}
		cols = append(cols, Column{})
		copy(cols[toIdx+1:], cols[toIdx:])
		cols[toIdx] = col
		b.Columns = cols
	})
}

// ---- 初始数据（用于真实演示）----

func seedBoards() []Board {
	return []Board{
		{
			ID: "b-work", Title: "产品研发", Emoji: "🚀",
			Tags: []Tag{
				{ID: "t1", Text: "紧急", Color: "#ef4444"},
				{ID: "t2", Text: "设计", Color: "#a855f7"},
				{ID: "t3", Text: "后端", Color: "#3b82f6"},
			},
			Columns: []Column{
				{ID: "c-todo", Title: "待办", Cards: []Card{
					{ID: "k1", Name: "设计登录页视觉稿", Description: "按苹果风格令牌出高保真稿", Color: "#a855f7", Tags: []Tag{{ID: "t2", Text: "设计", Color: "#a855f7"}}, Tasks: []Task{{ID: "t1", Name: "线框", Finished: true}, {ID: "t2", Name: "配色", Finished: false}}},
					{ID: "k2", Name: "修复滚动裁剪 bug", Description: "overflow 容器数字溢出", Color: "#ef4444", Tags: []Tag{{ID: "t1", Text: "紧急", Color: "#ef4444"}}, Tasks: []Task{}},
					{ID: "k3", Name: "整理 API 文档", Description: "", Color: "", Tags: []Tag{}, Tasks: []Task{}},
				}},
				{ID: "c-doing", Title: "进行中", Cards: []Card{
					{ID: "k4", Name: "GX 编译器 sig 语义", Description: "读写转换下沉到编译器", Color: "#3b82f6", Tags: []Tag{{ID: "t3", Text: "后端", Color: "#3b82f6"}}, Tasks: []Task{{ID: "t3", Name: "读转换", Finished: true}, {ID: "t4", Name: "写转换", Finished: true}, {ID: "t5", Name: "回归测试", Finished: false}}},
					{ID: "k5", Name: "录制演示视频", Description: "离屏真渲染 + ffmpeg", Color: "", Tags: []Tag{}, Tasks: []Task{}},
				}},
				{ID: "c-review", Title: "待验收", Cards: []Card{
					{ID: "k6", Name: "ffmpeg 随包裁剪版", Description: "h264/hevc/aac 白名单", Color: "#22c55e", Tags: []Tag{{ID: "t3", Text: "后端", Color: "#3b82f6"}}, Tasks: []Task{}},
				}},
				{ID: "c-done", Title: "已完成", Cards: []Card{
					{ID: "k7", Name: "推送 gox-backend", Description: "", Color: "", Tags: []Tag{}, Tasks: []Task{}},
					{ID: "k8", Name: "推送 vidpeek", Description: "", Color: "", Tags: []Tag{}, Tasks: []Task{}},
				}},
			},
		},
		{
			ID: "b-life", Title: "生活清单", Emoji: "🌱",
			Tags: []Tag{},
			Columns: []Column{
				{ID: "c-l1", Title: "想做", Cards: []Card{
					{ID: "l1", Name: "周末爬山", Description: "", Color: "", Tags: []Tag{}, Tasks: []Task{}},
					{ID: "l2", Name: "读《设计心理学》", Description: "", Color: "", Tags: []Tag{}, Tasks: []Task{}},
				}},
				{ID: "c-l2", Title: "进行中", Cards: []Card{
					{ID: "l3", Name: "学做手冲咖啡", Description: "", Color: "", Tags: []Tag{}, Tasks: []Task{}},
				}},
				{ID: "c-l3", Title: "完成", Cards: []Card{}},
			},
		},
	}
}
