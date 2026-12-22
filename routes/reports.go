package routes

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/internal/reports"
	"github.com/muety/wakapi/middlewares"
	"github.com/muety/wakapi/models/view"
	"github.com/muety/wakapi/services"
)

type reportsPage struct {
	view.SharedLoggedInViewModel
	Sections                        []reports.Section
	Section                         reports.Section
	Panel                           reports.Panel
	Number                          int
	From, To, Person, Project, Team string
	Data                            reports.Table
}

func RegisterReports(router chi.Router, users services.IUserService, store *reports.Store) {
	r := chi.NewRouter()
	r.Use(middlewares.NewWebAuthenticateMiddleware(users).WithRedirectTarget(defaultErrorRedirectTarget()).WithRedirectErrorMessage("unauthorized").Handler)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "private, no-store")
			principal := middlewares.GetPrincipal(r)
			if principal == nil || !principal.IsAdmin {
				http.Error(w, "Acceso reservado al administrador", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		cfg := config.Get()
		q := r.URL.Query()
		vm := reportsPage{SharedLoggedInViewModel: view.SharedLoggedInViewModel{SharedViewModel: view.NewSharedViewModel(cfg, nil), User: middlewares.GetPrincipal(r)},
			Sections: store.Sections, Section: store.Sections[0], Person: q.Get("persona"), Project: q.Get("proyecto"), Team: q.Get("equipo")}
		for _, section := range vm.Sections {
			if section.Slug == q.Get("section") {
				vm.Section = section
				break
			}
		}
		vm.Number, _ = strconv.Atoi(q.Get("panel"))
		if vm.Number < 0 || vm.Number >= len(vm.Section.Panels) {
			vm.Number = 0
		}
		vm.Panel = vm.Section.Panels[vm.Number]
		zone, err := time.LoadLocation("America/Guatemala")
		if err != nil {
			http.Error(w, "Zona horaria no disponible", 500)
			return
		}
		today := time.Now().In(zone)
		vm.From, vm.To = q.Get("from"), q.Get("to")
		if vm.From == "" {
			vm.From = today.AddDate(0, 0, -29).Format(time.DateOnly)
		}
		if vm.To == "" {
			vm.To = today.Format(time.DateOnly)
		}
		start, err1 := time.ParseInLocation(time.DateOnly, vm.From, zone)
		end, err2 := time.ParseInLocation(time.DateOnly, vm.To, zone)
		if err1 != nil || err2 != nil || end.Before(start) {
			http.Error(w, "Revisa el rango de fechas.", 400)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		vm.Data, err = store.Read(ctx, vm.Panel, pgx.NamedArgs{"start_time": start, "end_time": end.AddDate(0, 0, 1), "persona": vm.Person, "proyecto": vm.Project, "equipo": vm.Team})
		if err != nil {
			slog.Warn("could not load native report", "section", vm.Section.Slug, "panel", vm.Number)
			vm.Error = "No se pudo consultar la base de reportes."
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		if err := templates["reports.tpl.html"].Execute(w, vm); err != nil {
			slog.Error("could not render reports template", "error", err)
		}
	})
	r.Post("/", func(w http.ResponseWriter, r *http.Request) {
		origin, err := url.Parse(config.Get().Server.GetPublicUrl())
		if err != nil || r.Header.Get("Origin") != origin.Scheme+"://"+origin.Host {
			http.Error(w, "Origen inválido", 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		if err = r.ParseForm(); err != nil {
			http.Error(w, "Formulario inválido", 400)
			return
		}
		field := func(key string) string { return strings.TrimSpace(r.PostForm.Get(key)) }
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		section := field("action")
		username := field("username")
		if username == "" {
			http.Error(w, "Falta el usuario", 400)
			return
		}
		switch section {
		case "metas":
			g := reports.Goal{Username: username, Name: field("name"), Period: field("period"), Project: field("project"), Language: field("language"), Since: field("since")}
			g.Minutes, _ = strconv.Atoi(field("minutes"))
			_, dateErr := time.Parse(time.DateOnly, g.Since)
			if g.Name == "" || dateErr != nil || g.Minutes <= 0 || g.Minutes > 10080 || (g.Period != "day" && g.Period != "week") {
				http.Error(w, "Revisa el nombre, fecha, período y minutos de la meta.", 400)
				return
			}
			err = store.SaveGoal(ctx, g)
		case "equipos":
			if field("team") == "" {
				http.Error(w, "Falta el equipo", 400)
				return
			}
			err = store.SaveTeam(ctx, username, field("team"))
		default:
			http.Error(w, "Acción inválida", 400)
			return
		}
		if err != nil {
			http.Error(w, "No se pudo guardar el cambio.", 503)
			return
		}
		http.Redirect(w, r, config.Get().Server.BasePath+"/reports?section="+section, http.StatusSeeOther)
	})
	router.Mount("/reports", r)
}
