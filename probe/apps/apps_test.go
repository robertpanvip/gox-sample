package apps

import (
  "testing"
  gxscene "github.com/robertpanvip/gox-core/runtime/scene"
  playground "github.com/robertpanvip/gox-playground/ui"
)

func TestRegisterAll(t *testing.T) {
  if err := RegisterAll(); err != nil { t.Fatal(err) }
  // 每个蓝图 Build 都能产出真实 *gxscene.Instance
  builds := map[string]func() any{
    "dashboard": func() any { return buildDashboard() }, "filemanager": func() any { return buildFileManager() },
    "playground": func() any { return playgroundRef() },
  }
  for name, b := range builds {
    inst, ok := b().(*gxscene.Instance)
    if !ok || inst == nil || inst.Root() == nil { t.Errorf("%s Build 未产出真实实例", name) }
  }
}

func TestDashboardClickChangesSignal(t *testing.T) {
  dashTab(0); inst := buildDashboard()
  // 找到 data-action=tab-1 节点并派发 onClick
  var target *gxscene.Node
  var walk func(*gxscene.Node)
  walk = func(n *gxscene.Node){ if n==nil{return}; if v,ok:=n.Props["data-action"].(string);ok && v=="tab-1" { target=n; return }; for _,c:=range n.Children{walk(c)} }
  walk(inst.Root())
  if target == nil { t.Fatal("tab-1 节点未找到") }
  if !target.DispatchBubble("onClick", gxscene.EventContext{}) { t.Fatal("onClick 未命中 handler") }
  if dashTab() != 1 { t.Errorf("点击后 tab=%d want=1", dashTab()) }
}

func TestFileManagerClickSelects(t *testing.T) {
  fmSelected(-1); inst := buildFileManager()
  var target *gxscene.Node
  var walk func(*gxscene.Node)
  walk = func(n *gxscene.Node){ if n==nil{return}; if v,ok:=n.Props["data-action"].(string);ok && v=="select" { if idx,ok:=n.Props["data-index"].(string);ok && idx=="3" { target=n; return } }; for _,c:=range n.Children{walk(c)} }
  walk(inst.Root())
  if target == nil { t.Fatal("file row idx=3 未找到") }
  target.DispatchBubble("onClick", gxscene.EventContext{})
  if fmSelected() != 3 { t.Errorf("点击后 selected=%d want=3", fmSelected()) }
}

func playgroundRef() any { return playground.Playground() }
