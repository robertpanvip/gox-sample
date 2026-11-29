// Todo 状态机 —— 移植自常见 RN Todo 示例（SudarshanGiri/todo-app App.js 的核心逻辑）。
//   addTodo / toggleTodo / deleteTodo / clearCompleted / filter(all|active|completed)
// 逐分支对齐 RN，测试脚本用同一组操作序列对比两端，精确抓差异。
package main

import "strconv"
import "strings"

 type Todo_item struct {
    id        string
    text      string
    completed bool
}

 type Todo_store struct {
    items  []Todo_item
    next   int
}

 func New_store() Todo_store {
    return Todo_store{items: []Todo_item{}, next: 1}
}

// add_todo 对齐 RN addTodo：trim 非空才添加，id 递增，completed=false。
 func (s *Todo_store) Add_todo(raw string) bool {
    t := strings.TrimSpace(raw)
    if t == "" { return false }
    s.items = append(s.items, Todo_item{id: strconv.Itoa(s.next), text: t, completed: false})
    s.next++
    return true
}

// toggle_todo 对齐 RN toggleTodo：翻转指定 id 的 completed。
 func (s *Todo_store) Toggle_todo(id string) {
    for i := 0; i < len(s.items); i++ {
        if s.items[i].id == id {
            s.items[i].completed = !s.items[i].completed
            return
        }
    }
}

// delete_todo 对齐 RN deleteTodo。
 func (s *Todo_store) Delete_todo(id string) {
    out := []Todo_item{}
    for _, it := range s.items {
        if it.id != id { out = append(out, it) }
    }
    s.items = out
}

// clear_completed 对齐 RN clearCompleted。
 func (s *Todo_store) Clear_completed() {
    out := []Todo_item{}
    for _, it := range s.items {
        if !it.completed { out = append(out, it) }
    }
    s.items = out
}

// filter_todos 对齐 RN filteredTodos：all/active/completed。
 func (s *Todo_store) Filter_todos(f string) []Todo_item {
    out := []Todo_item{}
    for _, it := range s.items {
        if f == "active" && it.completed { continue }
        if f == "completed" && !it.completed { continue }
        out = append(out, it)
    }
    return out
}

// remaining 对齐 RN remainingCount。
 func (s *Todo_store) Remaining() int {
    n := 0
    for _, it := range s.items {
        if !it.completed { n++ }
    }
    return n
}
