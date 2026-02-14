package mcp

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

func TestRegistry_Register_List_Get(t *testing.T) {
	reg := NewRegistry()
	reg.Register(WebSearchTool{})
	reg.Register(VectorLookupTool{})

	list := reg.List()
	if len(list) != 2 {
		t.Errorf("List: got %d tools, want 2", len(list))
	}
	tool, ok := reg.Get("web_search")
	if !ok || tool == nil {
		t.Fatal("Get web_search: not found")
	}
	if tool.Metadata().Name != "web_search" {
		t.Errorf("Get web_search: name=%q", tool.Metadata().Name)
	}
	_, ok = reg.Get("nonexistent")
	if ok {
		t.Error("Get nonexistent: should not be found")
	}
}

func TestRegistry_Unregister(t *testing.T) {
	reg := NewRegistry()
	reg.Register(WebSearchTool{})
	reg.Unregister("web_search")
	list := reg.List()
	if len(list) != 0 {
		t.Errorf("after Unregister: got %d tools", len(list))
	}
	_, ok := reg.Get("web_search")
	if ok {
		t.Error("Get after Unregister: should not be found")
	}
}

func TestRegistry_ListWithCursor(t *testing.T) {
	reg := NewRegistry()
	reg.Register(SummarizeTool{})
	reg.Register(WebSearchTool{})
	reg.Register(VectorLookupTool{})

	page, next := reg.ListWithCursor("", 2)
	if len(page) != 2 {
		t.Errorf("first page: got %d, want 2", len(page))
	}
	if next == "" {
		t.Error("expected nextCursor for more results")
	}
	page2, next2 := reg.ListWithCursor(next, 2)
	if len(page2) < 1 {
		t.Errorf("second page: got %d", len(page2))
	}
	if next2 != "" {
		// might be empty if exactly 3 tools
	}
	all := reg.List()
	if len(page)+len(page2) != len(all) {
		t.Errorf("page counts: %d + %d != %d", len(page), len(page2), len(all))
	}
}

func TestVectorLookupTool_Metadata(t *testing.T) {
	var tool VectorLookupTool
	meta := tool.Metadata()
	if meta.Name != "vector_lookup" {
		t.Errorf("name: %q", meta.Name)
	}
	if meta.InputSchema.Type != "object" {
		t.Errorf("inputSchema.type: %q", meta.InputSchema.Type)
	}
	if _, ok := meta.InputSchema.Properties["query"]; !ok {
		t.Error("expected query in inputSchema.properties")
	}
}

func TestSummarizeTool_Invoke(t *testing.T) {
	var tool SummarizeTool
	ctx := context.Background()
	content, isErr, err := tool.Invoke(ctx, map[string]any{"text": "Some long text to summarize here."})
	if err != nil {
		t.Fatal(err)
	}
	if isErr {
		t.Error("expected isError false")
	}
	if len(content) != 1 || content[0].Type != "text" {
		t.Errorf("content: %+v", content)
	}
}

// Ensure ToolDef is round-trip JSON serializable for discovery.
func TestToolDef_JSON(t *testing.T) {
	reg := NewRegistry()
	RegisterDefaultTools(reg)
	list := reg.List()
	for _, def := range list {
		b, err := json.Marshal(def)
		if err != nil {
			t.Errorf("marshal %q: %v", def.Name, err)
			continue
		}
		var decoded ToolDef
		if err := json.Unmarshal(b, &decoded); err != nil {
			t.Errorf("unmarshal %q: %v", def.Name, err)
			continue
		}
		if !reflect.DeepEqual(decoded, def) {
			t.Errorf("round-trip %q: got %+v", def.Name, decoded)
		}
	}
}
