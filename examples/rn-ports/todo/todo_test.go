package main

import "testing"

// 对比测试：oracle 完全从 RN Todo 源码（SudarshanGiri/todo-app App.js）推导，
// 不引用 GX 实现。RN 状态：todos[{id,text,completed}]，filter，增删改/完成/清理。
type rnTodo struct {
	id, text string
	done     bool
}

type rnStore struct {
	items []rnTodo
	next  int
}

func (s *rnStore) add(raw string) bool {
	t := trimSpace(raw)
	if t == "" {
		return false
	}
	s.items = append(s.items, rnTodo{id: itoa(s.next), text: t})
	s.next++
	return true
}

func (s *rnStore) toggle(id string) {
	for i := range s.items {
		if s.items[i].id == id {
			s.items[i].done = !s.items[i].done
			return
		}
	}
}

func (s *rnStore) del(id string) {
	out := []rnTodo{}
	for _, it := range s.items {
		if it.id != id {
			out = append(out, it)
		}
	}
	s.items = out
}

func (s *rnStore) clearDone() {
	out := []rnTodo{}
	for _, it := range s.items {
		if !it.done {
			out = append(out, it)
		}
	}
	s.items = out
}

func (s *rnStore) filter(f string) []rnTodo {
	out := []rnTodo{}
	for _, it := range s.items {
		if f == "active" && it.done {
			continue
		}
		if f == "completed" && !it.done {
			continue
		}
		out = append(out, it)
	}
	return out
}

func (s *rnStore) remaining() int {
	n := 0
	for _, it := range s.items {
		if !it.done {
			n++
		}
	}
	return n
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n') {
		end--
	}
	return s[start:end]
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	out := ""
	for n > 0 {
		out = string(rune('0'+n%10)) + out
		n /= 10
	}
	return out
}

func gxItems(items []Todo_item) []rnTodo {
	out := make([]rnTodo, len(items))
	for i, it := range items {
		out[i] = rnTodo{id: it.id, text: it.text, done: it.completed}
	}
	return out
}

func assertItems(t *testing.T, got, want []rnTodo, ctx string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: 条目数 GX=%d RN=%d (got=%v want=%v)", ctx, len(got), len(want), got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("%s: 条目[%d] GX=%v RN=%v", ctx, i, got[i], want[i])
		}
	}
}

func TestTodo_Parity(t *testing.T) {
	g := New_store()
	r := &rnStore{next: 1}

	// 添加（含 trim/空串拒绝）
	for _, raw := range []string{" buy milk ", "", "  ", "write tests", "review"} {
		gAdd := g.Add_todo(raw)
		rAdd := r.add(raw)
		if gAdd != rAdd {
			t.Errorf("add(%q): GX=%v RN=%v", raw, gAdd, rAdd)
		}
	}
	assertItems(t, gxItems(g.items), r.items, "after adds")

	// 完成第 2 项
	g.Toggle_todo("2")
	r.toggle("2")
	assertItems(t, gxItems(g.items), r.items, "after toggle 2")
	if g.Remaining() != r.remaining() {
		t.Errorf("remaining: GX=%d RN=%d", g.Remaining(), r.remaining())
	}

	// filter
	for _, f := range []string{"all", "active", "completed"} {
		assertItems(t, gxItems(g.Filter_todos(f)), r.filter(f), "filter "+f)
	}

	// 删除第 1 项
	g.Delete_todo("1")
	r.del("1")
	assertItems(t, gxItems(g.items), r.items, "after delete 1")

	// 清理已完成
	g.Clear_completed()
	r.clearDone()
	assertItems(t, gxItems(g.items), r.items, "after clearCompleted")
}
