package mcpserver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"teams-mcp/internal/graph"
)

func TestCompactTeamsAndMessageLinks(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.WriteString(w, `{"value":[{"id":"id-7","displayName":"Ops | QA"}]}`); err != nil {
			t.Errorf("write teams response: %v", err)
		}
	}))
	defer s.Close()
	client, err := graph.NewClient(s.URL+"/v1.0/", "", s.Client())
	if err != nil {
		t.Fatal(err)
	}
	_, out, err := listJoinedTeams(client)(t.Context(), nil, ListJoinedTeamsInput{})
	if err != nil || !strings.Contains(out.Table, `| Ops \| QA | id-7 |`) {
		t.Fatalf("table=%+v err=%v", out, err)
	}
	link := lookupSummary(graph.ChatMessage{ID: "message-1"}, "19:chat", url.Values{"context": {`{"contextType":"chat"}`}}).MarkdownLink
	if !strings.Contains(link, "/l/message/19:chat/message-1?context=") {
		t.Fatal(link)
	}
}
