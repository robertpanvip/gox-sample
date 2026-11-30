package main

// parity_test.go：验证 probe 协议 backend-agnostic —— 同一份声明式 Scene
// 在三端产出一致的稳定身份（gx-name/kind/text）与属性面，且能力声明正确。

import (
	"testing"

	"github.com/robertpanvip/gox-core/runtime/probe"
)

func parityScene() probe.Scene {
	return probe.Scene{
		Viewport: []int{360, 240},
		Root: probe.SceneNode{
			Kind: "div", Name: "root",
			Props: map[string]string{"width": "360", "height": "240", "bg": "#0f172a"},
			Children: []probe.SceneNode{
				{Kind: "text", Text: "Checkout"},
				{Kind: "div", Name: "buyBtn", Props: map[string]string{"width": "120", "height": "44", "bg": "#f43f5e"}},
				{Kind: "div", Name: "price", Props: map[string]string{"font-size": "18", "color": "#fbbf24"}},
			},
		},
	}
}

// stableIdentity 抽取三端共有的稳定身份（忽略 ID/父子结构差异）。
func stableIdentity(snap *probe.Snapshot) map[string]probe.TreeNode {
	out := map[string]probe.TreeNode{}
	for _, n := range probe.FlattenTree(snap.Tree) {
		key := n.Name
		if key == "" {
			key = "text:" + n.Text
		}
		if key == "text:" || key == "" {
			continue
		}
		out[key] = *n
	}
	return out
}

func TestThreeBackendParity(t *testing.T) {
	scene := parityScene()
	results := map[string]*probe.Snapshot{}
	for _, name := range []string{"skia", "rust", "web"} {
		d, err := newDriver(name)
		if err != nil {
			t.Fatalf("%s: newDriver: %v", name, err)
		}
		root := probe.BuildScene(scene.Root)
		if err := d.Load(root, 360, 240); err != nil {
			d.Close()
			t.Fatalf("%s: Load: %v", name, err)
		}
		snap, err := d.Snapshot(probe.SnapshotOpts{WithTree: true})
		d.Close()
		if err != nil {
			t.Fatalf("%s: Snapshot: %v", name, err)
		}
		results[name] = snap
	}

	// 稳定身份：三端都应含 root/buyBtn/price 与 text:Checkout
	wantKeys := []string{"root", "buyBtn", "price", "text:Checkout"}
	for _, name := range []string{"skia", "rust", "web"} {
		id := stableIdentity(results[name])
		for _, k := range wantKeys {
			if _, ok := id[k]; !ok {
				t.Errorf("%s 缺少稳定身份 %q；got=%v", name, k, keysOf(id))
			}
		}
	}

	// 关键属性面一致（bg/color/font-size）
	checks := []struct{ name, key, attr, want string }{
		{"skia", "buyBtn", "bg", "#f43f5e"},
		{"rust", "buyBtn", "bg", "#f43f5e"},
		{"web", "buyBtn", "bg", "#f43f5e"},
		{"skia", "price", "color", "#fbbf24"},
		{"web", "price", "color", "#fbbf24"},
	}
	for _, c := range checks {
		id := stableIdentity(results[c.name])
		n, ok := id[c.key]
		if !ok {
			continue
		}
		if got := n.Props[c.attr]; got != c.want {
			t.Errorf("%s %s[%s]=%q want %q", c.name, c.key, c.attr, got, c.want)
		}
	}
}

func TestCapabilitiesMatrix(t *testing.T) {
	want := map[string]struct{ shot, tree, layout bool }{
		"skia": {true, true, true},
		"rust": {false, true, true},
		"web":  {false, true, true},
	}
	for name, w := range want {
		d, err := newDriver(name)
		if err != nil {
			t.Fatal(err)
		}
		cap := d.Capabilities()
		d.Close()
		if cap.Screenshot != w.shot || cap.Tree != w.tree || cap.Layout != w.layout {
			t.Errorf("%s cap = %+v want shot=%v tree=%v layout=%v", name, cap, w.shot, w.tree, w.layout)
		}
	}
}

func keysOf(m map[string]probe.TreeNode) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
