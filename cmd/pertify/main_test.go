package main

import (
	"testing"

	"moul.io/graphman"
)

func TestHighlightFocus(t *testing.T) {
	g := graphman.New()
	related := graphman.Edges{
		g.AddEdge("start", "parent"), g.AddEdge("parent", "focus"),
		g.AddEdge("focus", "child"), g.AddEdge("child", "end"),
		g.AddEdge("child", "focus"),
	}
	sibling := g.AddEdge("parent", "sibling")
	sibling.SetColor("green")
	other := g.AddEdge("sibling", "end")
	highlightFocus(g.GetVertex("focus"))
	for _, e := range related {
		if e.GetColor() != "red" {
			t.Errorf("missing highlight on %v", e)
		}
	}
	for id, want := range map[string]string{"start": "red", "parent": "red", "focus": "blue", "child": "red", "end": "red", "sibling": ""} {
		if got := g.GetVertex(id).GetColor(); got != want {
			t.Errorf("%s: got %q, want %q", id, got, want)
		}
	}
	if sibling.GetColor() != "green" || other.GetColor() != "" {
		t.Error("changed unrelated edges")
	}
}
