package ai

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"vibe-moggers/backend/internal/httpapi"
)

type cardAnswer struct {
	Choices []string `json:"choices"`
	Text string `json:"text"`
	Unknown bool `json:"unknown"`
	Version int64 `json:"version"`
}

type interviewState struct {
	Revision int64 `json:"revision"`
	Answers map[string]cardAnswer `json:"answers"`
}

var cardCatalog = json.RawMessage(`[{"id":"process","field":"context","title":"Где сейчас принимаете заказы?","hint":"Укажите все каналы, включая офлайн.","multi":true,"options":["WhatsApp","Instagram","Сайт"],"ids":["whatsapp","instagram","web"]},{"id":"people","field":"users","title":"Кто работает с заказами?","hint":"Кто будет пользоваться результатом каждый день?","multi":true,"options":["Менеджер","Бариста","Владелец"],"ids":["manager","barista","owner"]},{"id":"problem","field":"need","title":"На каком шаге возникают ошибки?","hint":"Опишите наблюдаемую проблему.","multi":false,"options":["Заказы теряются","Данные дублируются","Закупки приходится считать вручную"],"ids":["lost","duplicate","manual"]},{"id":"frequency","field":"usageScenario","title":"Как часто это происходит?","hint":"Можно привести пример за последнюю неделю.","multi":false,"options":["Ежедневно","Еженедельно","Реже"],"ids":["daily","weekly","rare"]},{"id":"impact","field":"need","title":"К чему приводит ошибка?","hint":"Сумму потерь указывать необязательно.","multi":true,"options":["Задержки","Лишние закупки","Жалобы клиентов"],"ids":["delays","surplus","complaints"]},{"id":"date","field":"deadline","title":"Есть ли согласованный срок?","hint":"Если даты нет, выберите «Не знаю».","multi":false,"options":[],"ids":[]}]`)

func validCard(id string, a cardAnswer) bool {
	var catalog []struct {
		ID string
		IDs []string
		Multi bool
	}
	if json.Unmarshal(cardCatalog, &catalog) != nil || a.Choices == nil ||
		utf8.RuneCountInString(a.Text) > 1000 || strings.ContainsRune(a.Text, 0) ||
		(a.Unknown && (a.Text != "" || len(a.Choices) > 0)) {
		return false
	}
	for _, q := range catalog {
		if q.ID != id {
			continue
		}
		allowed := map[string]bool{}
		for _, key := range q.IDs {
			allowed[key] = true
		}
		for _, key := range a.Choices {
			if !allowed[key] {
				return false
			}
			delete(allowed, key)
		}
		return q.Multi || len(a.Choices) <= 1
	}
	return false
}

func RegisterCards(db *sql.DB, logger *slog.Logger) func(*http.ServeMux) {
	return func(mux *http.ServeMux) {
		handle := func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			fail := func(err error) { httpapi.Fail(w, logger, err) }
			owner, err := httpapi.Actor(r, "business")
			if err != nil {
				fail(err)
				return
			}
			ctx, draft := r.Context(), r.PathValue("draft")
			if !httpapi.UUID(draft) {
				fail(httpapi.Invalid(map[string]string{"draft": "Expected UUID"}))
				return
			}
			state := interviewState{Answers: map[string]cardAnswer{}}
			var raw []byte
			err = db.QueryRowContext(ctx, `SELECT revision, answers FROM interview_revisions
				WHERE owner_id=$1 AND draft_id=$2 ORDER BY revision DESC LIMIT 1`, owner, draft).Scan(&state.Revision, &raw)
			if err == nil {
				err = json.Unmarshal(raw, &state.Answers)
			}
			if err != nil && err != sql.ErrNoRows {
				fail(err)
				return
			}
			if r.Method == "PUT" {
				var in interviewState
				if err := httpapi.Decode(w, r, &in); err != nil {
					fail(err)
					return
				}
				stale := httpapi.Problem(409, "stale_interview", "Reload interview")
				if in.Revision != state.Revision {
					fail(stale)
					return
				}
				if in.Answers == nil {
					fail(httpapi.Invalid(map[string]string{"answers": "Expected answers"}))
					return
				}
				for id, a := range in.Answers {
					if !validCard(id, a) {
						fail(httpapi.Invalid(map[string]string{"answers": "Invalid answer"}))
						return
					}
					old := state.Answers[id]
					a.Version = old.Version
					before, _ := json.Marshal(old)
					after, _ := json.Marshal(a)
					if string(before) != string(after) {
						a.Version = state.Revision + 1
					}
					in.Answers[id] = a
				}
				raw, _ = json.Marshal(in.Answers)
				err = db.QueryRowContext(ctx, `INSERT INTO interview_revisions VALUES ($1,$2,$3,$4)
					ON CONFLICT DO NOTHING RETURNING revision`, owner, draft, state.Revision+1, string(raw)).Scan(&state.Revision)
				if err == sql.ErrNoRows {
					fail(stale)
					return
				}
				if err != nil {
					fail(err)
					return
				}
				state.Answers = in.Answers
			}
			httpapi.Data(w, 200, map[string]any{"state": state, "questions": cardCatalog})
		}
		mux.HandleFunc("GET /api/interviews/{draft}", handle)
		mux.HandleFunc("PUT /api/interviews/{draft}", handle)
	}
}
