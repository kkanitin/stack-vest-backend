package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	stockdomain "github.com/kanitin/stackvest/backend/internal/domain/stock"
	watchlistuc "github.com/kanitin/stackvest/backend/internal/usecase/watchlist"
)

// matchingSearcher accepts every symbol, so a watchlist add gets past symbol validation.
type matchingSearcher struct{}

func (matchingSearcher) SearchSymbol(string) ([]stockdomain.Match, error) {
	return []stockdomain.Match{{Symbol: "AAPL", Type: "stock"}}, nil
}
func (matchingSearcher) SearchName(string) ([]stockdomain.Match, error) { return nil, nil }

func newMatchingWatchlistRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	uc := watchlistuc.NewWatchlistUseCase(&stubWatchlistRepo{}, &stubWatchlistUserRepo{}, matchingSearcher{})
	r := gin.New()
	NewWatchlistHandler(uc).RegisterRoutes(r.Group(""))
	return r
}

// TestTextLengthLimits checks every limited text field at its limit (accepted) and one
// character over (400 with a message naming the field). The limits must match the
// VARCHAR(n) columns in migration 000015. "é" is two bytes, so it also proves the limit
// counts characters, as Postgres does.
func TestTextLengthLimits(t *testing.T) {
	portfolios := newPortfolioRouter(&mockPortfolioRepo{getPortfolio: ownedPortfolio})
	watchlist := newMatchingWatchlistRouter()

	const (
		tx  = `{"symbol":"AAPL","name":"Apple","side":"buy","quantity":5,"price":190,"date":"2024-03-01"}`
		pos = `{"symbol":"AAPL","name":"Apple","shares":1,"avgCost":100}`
		wl  = `{"symbol":"AAPL","name":"Apple"}`
	)
	text := func(n int) any { return strings.Repeat("é", n) }
	categories := func(n int) any {
		out := make([]string, n)
		for i := range out {
			out[i] = "tech"
		}
		return out
	}
	oneCategory := func(n int) any { return []string{strings.Repeat("é", n)} }

	tests := []struct {
		name         string
		router       http.Handler
		method, path string
		base, field  string
		limit        int
		value        func(int) any
		wantOK       int
		wantMsg      string
	}{
		{"create portfolio name", portfolios, http.MethodPost, "/portfolios", `{"name":"Mine"}`, "name", 200, text, http.StatusCreated, "name must be at most 200 characters"},
		{"create portfolio description", portfolios, http.MethodPost, "/portfolios", `{"name":"Mine"}`, "description", 500, text, http.StatusCreated, "description must be at most 500 characters"},
		{"update portfolio name", portfolios, http.MethodPatch, "/portfolios/pf1", `{}`, "name", 200, text, http.StatusOK, "name must be at most 200 characters"},
		{"update portfolio description", portfolios, http.MethodPatch, "/portfolios/pf1", `{}`, "description", 500, text, http.StatusOK, "description must be at most 500 characters"},
		{"add position symbol", portfolios, http.MethodPost, "/portfolios/pf1/positions", pos, "symbol", 20, text, http.StatusCreated, "symbol must be at most 20 characters"},
		{"add position name", portfolios, http.MethodPost, "/portfolios/pf1/positions", pos, "name", 200, text, http.StatusCreated, "name must be at most 200 characters"},
		{"create transaction symbol", portfolios, http.MethodPost, "/portfolios/pf1/transactions", tx, "symbol", 20, text, http.StatusCreated, "symbol must be at most 20 characters"},
		{"create transaction name", portfolios, http.MethodPost, "/portfolios/pf1/transactions", tx, "name", 200, text, http.StatusCreated, "name must be at most 200 characters"},
		{"create transaction note", portfolios, http.MethodPost, "/portfolios/pf1/transactions", tx, "note", 500, text, http.StatusCreated, "note must be at most 500 characters"},
		{"watchlist symbol", watchlist, http.MethodPost, "/watchlist", wl, "symbol", 20, text, http.StatusCreated, "symbol must be at most 20 characters"},
		{"watchlist name", watchlist, http.MethodPost, "/watchlist", wl, "name", 200, text, http.StatusCreated, "name must be at most 200 characters"},
		{"watchlist type", watchlist, http.MethodPost, "/watchlist", wl, "type", 50, text, http.StatusCreated, "type must be at most 50 characters"},
		{"watchlist category count", watchlist, http.MethodPost, "/watchlist", wl, "category", 20, categories, http.StatusCreated, "category must have at most 20 items"},
		{"watchlist category length", watchlist, http.MethodPost, "/watchlist", wl, "category", 50, oneCategory, http.StatusCreated, "category[0] must be at most 50 characters"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			send := func(n int) (int, string) {
				var body map[string]any
				if err := json.Unmarshal([]byte(tc.base), &body); err != nil {
					t.Fatal(err)
				}
				body[tc.field] = tc.value(n)
				raw, err := json.Marshal(body)
				if err != nil {
					t.Fatal(err)
				}
				w := doJSON(tc.router, tc.method, tc.path, string(raw))
				if w.Code < 400 {
					return w.Code, ""
				}
				return w.Code, errorMessage(t, w)
			}
			if code, msg := send(tc.limit); code != tc.wantOK {
				t.Errorf("at limit: expected %d, got %d (%s)", tc.wantOK, code, msg)
			}
			if code, msg := send(tc.limit + 1); code != http.StatusBadRequest || msg != tc.wantMsg {
				t.Errorf("over limit: expected 400 %q, got %d %q", tc.wantMsg, code, msg)
			}
		})
	}
}

// A body that cannot be read must not be reported as a missing name.
func TestCreatePortfolioHandler_MalformedBodyMessage(t *testing.T) {
	w := doJSON(newPortfolioRouter(&mockPortfolioRepo{}), http.MethodPost, "/portfolios", `{"name":1}`)
	if msg := errorMessage(t, w); w.Code != http.StatusBadRequest || msg != "invalid request body" {
		t.Fatalf("expected 400 invalid request body, got %d %q", w.Code, msg)
	}
}
