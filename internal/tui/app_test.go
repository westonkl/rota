package tui

import (
	"image/color"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	gofsrs "github.com/open-spaced-repetition/go-fsrs/v4"

	"github.com/westonkl/rota/internal/card"
	"github.com/westonkl/rota/internal/db"
	"github.com/westonkl/rota/internal/fsrs"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

func TestAppModelKeyHandlingAndView(t *testing.T) {
	store, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open memory db: %v", err)
	}
	defer store.Close()

	c := &card.Card{
		ID:         "card-1",
		Hash:       "hash-1",
		Deck:       "golang",
		FilePath:   "/tmp/notes.md",
		LineNumber: 1,
		Type:       card.TypeQA,
		Prompt:     "What is a goroutine?",
		Answer:     "A lightweight thread.",
		Tags:       []string{"go"},
	}
	if _, err := store.SyncFileCards(c.FilePath, []*card.Card{c}); err != nil {
		t.Fatalf("failed to sync card: %v", err)
	}

	sched := fsrs.NewScheduler(fsrs.DefaultConfig())
	model := NewAppModel(store, sched, []*card.Card{c})

	if model.Init() == nil {
		t.Fatal("expected Init() to return RequestBackgroundColor cmd")
	}

	v := model.View()
	if !v.AltScreen {
		t.Fatal("expected View().AltScreen to be true")
	}
	if !strings.Contains(stripANSI(v.Content), "What is a goroutine?") {
		t.Fatalf("expected unrevealed view to contain prompt, got:\n%s", v.Content)
	}

	// Space reveals the answer.
	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	model = updated.(*AppModel)
	if !model.revealed {
		t.Fatal("expected card to be revealed after pressing space")
	}
	v = model.View()
	if !strings.Contains(stripANSI(v.Content), "A lightweight thread.") {
		t.Fatalf("expected revealed view to contain answer, got:\n%s", v.Content)
	}

	// Arrow Up grades Good and finishes the single-card session.
	updated, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	model = updated.(*AppModel)
	if model.goodCount != 1 || model.state != StateFinished {
		t.Fatalf("expected goodCount=1 and StateFinished, got goodCount=%d state=%v", model.goodCount, model.state)
	}

	// Quit via Enter on finished screen.
	_, cmd := model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected quit command on Enter when finished")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("expected QuitMsg, got %T", cmd())
	}

	// Verify ctrl+c, esc, and q quit from reviewing state.
	for _, msg := range []tea.KeyPressMsg{
		{Code: 'c', Mod: tea.ModCtrl},
		{Code: tea.KeyEsc},
		{Code: 'q', Text: "q"},
	} {
		m := NewAppModel(store, sched, []*card.Card{c})
		_, quitCmd := m.Update(msg)
		if quitCmd == nil {
			t.Fatalf("expected quit cmd for %q", msg.String())
		}
		if _, ok := quitCmd().(tea.QuitMsg); !ok {
			t.Fatalf("expected QuitMsg for %q, got %T", msg.String(), quitCmd())
		}
	}
}

func TestThemeAndBackgroundColorMsg(t *testing.T) {
	t.Setenv("ROTA_THEME", "")
	t.Setenv("COLORFGBG", "")
	t.Cleanup(func() {
		SetTheme("dark")
	})

	SetTheme("light")
	if !IsLightMode() {
		t.Fatal("expected IsLightMode() to be true for light theme")
	}
	if ColorPrimary != lipgloss.Color("#1d4ed8") {
		t.Fatalf("expected light ColorPrimary, got %v", ColorPrimary)
	}

	SetTheme("dark")
	if IsLightMode() {
		t.Fatal("expected IsLightMode() to be false for dark theme")
	}
	if ColorPrimary != lipgloss.Color("#7aa2f7") {
		t.Fatalf("expected dark ColorPrimary, got %v", ColorPrimary)
	}

	SetTheme("auto")
	model := NewAppModel(nil, nil, nil)
	model.Update(tea.BackgroundColorMsg{Color: color.RGBA{R: 255, G: 255, B: 255, A: 255}})
	if !IsLightMode() {
		t.Fatal("expected IsLightMode() to switch to true on light BackgroundColorMsg")
	}
	if ColorPrimary != lipgloss.Color("#1d4ed8") {
		t.Fatalf("expected light ColorPrimary after BackgroundColorMsg, got %v", ColorPrimary)
	}

	model.Update(tea.BackgroundColorMsg{Color: color.RGBA{R: 0, G: 0, B: 0, A: 255}})
	if IsLightMode() {
		t.Fatal("expected IsLightMode() to switch to false on dark BackgroundColorMsg")
	}
}

func TestRenderMarkdownAndStatsView(t *testing.T) {
	out := RenderMarkdown("**hello** `world`", 80)
	if !strings.Contains(out, "hello") || !strings.Contains(out, "world") {
		t.Fatalf("unexpected RenderMarkdown output: %q", out)
	}

	stats := &db.StatsSummary{
		TotalCards:    5,
		DueToday:      2,
		CurrentStreak: 3,
		RetentionRate: 90.0,
		TotalReviews:  4,
		ReviewsByDay:  map[string]int{},
		RatingsCount: map[gofsrs.Rating]int{
			gofsrs.Again: 1,
			gofsrs.Hard:  0,
			gofsrs.Good:  2,
			gofsrs.Easy:  1,
		},
		DeckBreakdown: []db.DeckSummary{
			{Name: "golang", TotalCards: 5, NewCards: 2, LearningCards: 1, DueCards: 2},
		},
	}
	rendered := RenderStatsView(stats)
	if !strings.Contains(rendered, "ROTA SPACED REPETITION STATISTICS") || !strings.Contains(rendered, "golang") {
		t.Fatalf("unexpected RenderStatsView output:\n%s", rendered)
	}
}
